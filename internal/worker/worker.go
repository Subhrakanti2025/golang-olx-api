package worker

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/Subhrakanti2025/golang-olx-api/internal/jobs"
	"github.com/Subhrakanti2025/golang-olx-api/internal/normalize"
	"github.com/Subhrakanti2025/golang-olx-api/internal/storage"
)

const (
	maxAttempts = 10
	sleepTime   = time.Second * 30
	maxHeight   = 2085
	maxWidth    = 2085
	Quality     = 85
)

var ErrPermanent = errors.New("Unwanted error")

func permanentF(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrPermanent, fmt.Sprintf(format, args...))
}

type dbStruct struct {
	db      *sql.DB
	storage *storage.StoreClient
	logger  *slog.Logger
}
type processPayload struct {
	id       uuid.UUID
	kind     string
	payload  []byte
	attempts int64
}

func NewDbConstructorForWorker(db *sql.DB, logger *slog.Logger, storage *storage.StoreClient) *dbStruct {
	return &dbStruct{
		db:      db,
		storage: storage,
		logger:  logger,
	}
}

func (db *dbStruct) Run(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			db.logger.Info("worker shutting down")
			return
		}

		fmt.Println("worker running...")
		isNoRow, err := db.claimAndProcess(ctx)
		if isNoRow {
			time.Sleep(sleepTime)
		}
		if err != nil {
			db.logger.Error("error", "check error", err)
		}
	}
}

func (db *dbStruct) claimAndProcess(ctx context.Context) (bool, error) {
	var process processPayload
	err := db.db.QueryRowContext(ctx, `
    UPDATE jobs
    SET
        attempts = attempts + 1,
        run_after = NOW() + LEAST(
            INTERVAL '30 seconds' * POWER(2, attempts),
            INTERVAL '1 hour'
        )
    WHERE id = (
        SELECT id
        FROM jobs
        WHERE attempts < $1
          AND run_after <= NOW()
        ORDER BY created_at
        FOR UPDATE SKIP LOCKED
        LIMIT 1
    )
    RETURNING id, kind, payload, attempts
`, maxAttempts).Scan(
		&process.id,
		&process.kind,
		&process.payload,
		&process.attempts,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	processErr := db.process(process.id, process.kind, process.payload, ctx)
	if errors.Is(processErr, ErrPermanent) || (process.attempts >= maxAttempts && processErr != nil) {
		db.deadLetter(process.id, process.kind, process.payload, ctx)
		return false, processErr
	}
	if processErr != nil {
		_, err := db.db.ExecContext(ctx, `UPDATE jobs SET last_error=$1 WHERE id =$2`, processErr.Error(), process.id)
		if err != nil {
			db.logger.Error("error", "err", err)
		}
		return false, processErr
	}
	return false, nil
}

func (db *dbStruct) deadLetter(
	id uuid.UUID,
	kind string,
	payload []byte,
	ctx context.Context,
) {
	listingId, ok := db.listingIdFind(kind, payload)
	if !ok {
		_, err := db.db.ExecContext(ctx, `DELETE FROM jobs WHERE id =$1`, id)
		if err != nil {
			db.logger.Error("failed to delete job", "job_id", id, "kind", kind, "error", err)
		}
		return
	}

	err := db.FinalizeListingJob(id, kind, listingId, ctx, "reject")
	if err != nil {
		db.logger.Error("listing update error", "error", err)
	}

}

func (db *dbStruct) listingIdFind(
	kind string,
	payload []byte,
) (uuid.UUID, bool) {
	switch kind {
	case jobs.KindProcessImage:
		var p jobs.ProcessImagePayload

		if err := json.Unmarshal(payload, &p); err != nil {
			return uuid.Nil, false
		}

		if p.ListingID == uuid.Nil {
			return uuid.Nil, false
		}

		return p.ListingID, true

	default:
		return uuid.Nil, false
	}
}

func (db *dbStruct) process(
	id uuid.UUID,
	kind string,
	payload []byte,
	ctx context.Context,
) error {
	switch kind {
	case jobs.KindProcessImage:
		var p jobs.ProcessImagePayload

		unmarshalErr := json.Unmarshal(payload, &p)
		if unmarshalErr != nil {
			return permanentF("unmarshal err %v", unmarshalErr)
		}

		return db.imageProcess(id, kind, p, ctx)

	default:
		return permanentF("%s type of job not found", kind)
	}
}

func (db *dbStruct) imageProcess(id uuid.UUID, kind string, payload jobs.ProcessImagePayload, ctx context.Context) error {
	// use for memory uses make create predefine memory where normal slice dynamic its allocate bigger memory when slice grow automatically
	normalizeImage := make([][]byte, 0, len(payload.Sources))
	for _, source := range payload.Sources {
		imageSource, err := db.storage.GetImage(ctx, source.UploadUrl)
		if err != nil {
			if errors.Is(err, storage.ErrorObjNotFound) {
				// add logger
				// reject listing as well delete jobs because image source not found in storage
				return db.FinalizeListingJob(id, kind, payload.ListingID, ctx, "reject")

			}
			return fmt.Errorf("get upload %q: %w", source.UploadUrl, err)
		}

		normalizeSrc, normalizeErr := normalize.NormalizeImage(bytes.NewReader(imageSource), maxWidth, maxHeight, Quality)

		if normalizeErr != nil {
			return permanentF("normalize error %q: %v", source.UploadUrl, normalizeErr)
		}

		normalizeImage = append(normalizeImage, normalizeSrc)
	}

	for index, img := range normalizeImage {
		storePromoteErr := db.storage.PutImage(ctx, payload.Sources[index].ObjUrl, bytes.NewReader(img))

		if storePromoteErr != nil {
			// delete what listing
			return fmt.Errorf("put %w", storePromoteErr)
		}
	}
	// ready make it constant
	return db.FinalizeListingJob(id, kind, payload.ListingID, ctx, "ready")
}

func (db *dbStruct) FinalizeListingJob(id uuid.UUID, kind string, listingId uuid.UUID, ctx context.Context, status string) error {
	tx, err := db.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("transaction error: %w", err)
	}
	defer tx.Rollback()
	_, updateErr := tx.ExecContext(ctx, `
	UPDATE listing SET status = $1 WHERE id = $2;
	`, status, listingId)
	if updateErr != nil {
		return fmt.Errorf("Update err %w", updateErr)
	}
	_, deleteErr := tx.ExecContext(ctx, `
	DELETE FROM jobs WHERE id = $1
	`, id)
	if deleteErr != nil {
		return fmt.Errorf("Delete err %w", deleteErr)
	}

	commitErr := tx.Commit()
	if commitErr != nil {
		return fmt.Errorf("Failed to commit transaction %w", commitErr)
	}

	return nil
}
