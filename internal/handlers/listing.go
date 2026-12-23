package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"time"

	"github.com/Subhrakanti2025/golang-olx-api/internal/httpx"
	"github.com/Subhrakanti2025/golang-olx-api/internal/jobs"
	"github.com/Subhrakanti2025/golang-olx-api/internal/middleware"
	"github.com/Subhrakanti2025/golang-olx-api/internal/storage"
	"github.com/google/uuid"
)

type listing struct {
	Id          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Price       int       `json:"price"`
	City        string    `json:"city"`
	CreatedAt   time.Time `json:"created_at"`
}

type dbStruct struct {
	db      *sql.DB
	logger  *slog.Logger
	storage *storage.StoreClient
}

// that also the example of closure factory read about this as well closure
// func (d dbStruct) List(db *sql.DB) http.HandlerFunc {
// 	return func(w http.ResponseWriter, r *http.Request) {

func NewDbConstructor(db *sql.DB, logger *slog.Logger, storage *storage.StoreClient) *dbStruct {
	return &dbStruct{
		db:      db,
		logger:  logger,
		storage: storage,
	}
}
func (db dbStruct) List(w http.ResponseWriter, r *http.Request) {
	// request scoped context
	// Get the context of the incoming HTTP request.
	// If the client cancels the request (e.g., closes the page,
	// reloads it, or stops	 the request in Postman), the context
	// is canceled when Go detects the disconnection.
	// Database queries using this context can then stop,
	// avoiding unnecessary work.
	ctx := r.Context()

	// GetRequestId retrieves the request ID stored in the context by our middleware.
	//
	// We use a custom, unexported context key type (`ctxType`) and an
	// unexported key (`ctxRequestId`) to reduce accidental key collisions
	// with other packages.
	//
	// GetRequestId provides a controlled way for other packages to read
	// the request ID without exposing the context key itself.
	//
	// Note: This does not prevent intentional overwriting if the same key
	// is reused within our package or by code that can access that key.
	requestId := middleware.GetRequestId(ctx)

	db.logger.Info("Info", "request id", requestId)

	// pg_sleep(20) adds a 20-second delay for testing request cancellation.
	// If the client cancels the request, r.Context() signals cancellation to QueryContext,
	// allowing the database query to be cancelled instead of continuing unnecessarily.
	// Remove pg_sleep(20) after testing.
	rows, err := db.db.QueryContext(ctx, `SELECT id, title, description, price, city, created_at
			FROM listing ORDER BY created_at DESC
			LIMIT 200
			`)
	if err != nil {
		db.logger.Error("Error", "request id", requestId, "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	list := []listing{}
	for rows.Next() {
		var l listing
		err := rows.Scan(&l.Id, &l.Title, &l.Description, &l.Price, &l.City, &l.CreatedAt)
		if err != nil {
			db.logger.Error("Error", "request id", requestId, "err", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		list = append(list, l)
	}
	if rows.Err() != nil {
		log.Printf("error from rows %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(list)
}

func (db dbStruct) DeleteList(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")

	_, err := db.db.ExecContext(ctx, `DELETE FROM listing where id=$1`, id)

	if err != nil {
		log.Printf("error from whene user delete some of information %v", err)
		// http.Error(w, "inter server error", http.StatusInternalServerError)

		// create custome error
		httpx.Error(w, http.StatusInternalServerError, "Something went wrong", httpx.InvalidID())
		return
	}
	w.WriteHeader(http.StatusOK)
}

// read mass assignment

func (db dbStruct) CreateList(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	contextId := middleware.GetRequestId(ctx)

	userId, ok := middleware.GetUserIdFromMiddleWare(ctx)
	if !ok {
		db.logger.Error("error", "request id", contextId, "error", "User id not found within context")
		httpx.Error(w, http.StatusBadRequest, "Something went wrong", httpx.InternalServerError())
		return
	}
	var list CreateListingRequest
	var res CreateListingResponse
	err := json.NewDecoder(r.Body).Decode(&list)
	if err != nil {
		db.logger.Error("error", "request id", contextId, "error", err)
		httpx.Error(w, http.StatusBadRequest, "Invalid JSON", httpx.BadRequest())
		return
	}
	if err := list.Validator(); err != nil {
		var validatorErr ValidatorError
		errors.As(err, &validatorErr)
		db.logger.Error("error", "request_id", contextId, "error", err)
		httpx.ValidatorError(w, http.StatusUnprocessableEntity, err.Error(), httpx.ValidationError(), validatorErr.Field)
		return
	}
	listingId := uuid.New()
	imagesSource := []jobs.ImageSourceObj{}
	imagesKey := []string{}
	for _, imgUrl := range list.ImageUrls {
		imgId, _, err := getImageId(userId, imgUrl)
		if err != nil {
			db.logger.Error("error", "request_id", contextId, "error", err)
			httpx.ValidatorError(w, http.StatusBadRequest, err.Error(), httpx.BadRequest(), "image")
			return
		}
		objUrl := generateImageListingKey(listingId, imgId)
		imagesKey = append(imagesKey, generateImageKey(imgId))
		imagesSource = append(imagesSource, jobs.ImageSourceObj{
			UploadUrl: imgUrl,
			ObjUrl:    objUrl,
		})
	}

	for _, imgObj := range imagesSource {
		result, error := db.storage.Head(ctx, imgObj.UploadUrl)
		if error != nil {
			if errors.Is(err, storage.ErrorObjNotFound) {
				db.logger.Error("error", "request_id", contextId, "error", storage.ErrorObjNotFound)
				httpx.ValidatorError(w, http.StatusBadRequest, "Image url not found", httpx.BadRequest(), "image")
				return
			}

			db.logger.Error("error", "request_id", contextId, "error", error)
			httpx.ValidatorError(w, http.StatusBadRequest, error.Error(), httpx.BadRequest(), "image")
			return
		}

		if *result.ContentLength <= 0 || *result.ContentLength > fileSize {
			db.logger.Error("error", "request_id", contextId, "error", "Image length is not allowed")
			httpx.ValidatorError(w, http.StatusBadRequest, "Image length is not allowed", httpx.BadRequest(), "image")
			return
		}

		_, ok := imageExtension[*result.ContentType]
		if !ok {
			message := fmt.Sprintf("%s image extension not supported", *result.ContentType)
			db.logger.Error("error", "request_id", contextId, "error", message)
			httpx.ValidatorError(w, http.StatusBadRequest, message, httpx.BadRequest(), "image")
			return
		}

	}
	tx, txError := db.db.BeginTx(ctx, nil)
	if txError != nil {
		db.logger.Error("error", "request_id", contextId, "error", "Transaction  commit failed")
		httpx.Error(w, http.StatusInternalServerError, "Something went wrong", httpx.InternalServerError())
		return
	}

	defer tx.Rollback()

	row := tx.QueryRowContext(ctx, `INSERT INTO listing (id,title,description,price,city,user_id) 
	VALUES ($1,$2,$3,$4,$5,$6) 
	RETURNING id,title,status,created_at`, listingId, list.Title, list.Description, list.Price, list.City, userId)

	scanErr := row.Scan(&res.Id, &res.Title, &res.Status, &res.CreatedAt)
	if scanErr != nil {
		db.logger.Error("error", "request id", contextId, "error", scanErr)
		httpx.Error(w, http.StatusInternalServerError, "Something went wrong", httpx.ListingNotFound())
		return
	}

	for index, imgKey := range imagesKey {
		_, imgInsertError := tx.ExecContext(ctx, `INSERT INTO images (listing_id,object_key,position)
		VALUES ($1,$2,$3)`, listingId, imgKey, int16(index))
		if imgInsertError != nil {
			db.logger.Error("error", "request_id", contextId, "error", imgInsertError)
			httpx.Error(w, http.StatusInternalServerError, "Something went wrong", httpx.InternalServerError())
			return
		}
	}

	jobsPayload, marshalError := json.Marshal(jobs.ProcessImagePayload{
		ListingID: listingId,
		Sources:   imagesSource,
	})
	if marshalError != nil {
		db.logger.Error("error", "request_id", contextId, "error", marshalError)
		httpx.Error(w, http.StatusInternalServerError, "Something went wrong", httpx.InternalServerError())
		return
	}
	_, jobsInsertError := tx.ExecContext(ctx, `INSERT INTO jobs (kind,payload) VALUES ($1,$2)`, jobs.KindProcessImage, jobsPayload)
	if jobsInsertError != nil {
		db.logger.Error("error", "request_id", contextId, "error", jobsInsertError)
		httpx.Error(w, http.StatusInternalServerError, "Something went wrong", httpx.InternalServerError())
		return
	}

	if txCommitError := tx.Commit(); txCommitError != nil {
		db.logger.Error("error", "request id", contextId, "error", "Commit failed")
		httpx.Error(w, http.StatusInternalServerError, "Something went wrong", httpx.ListingNotFound())
		return
	}
	db.logger.Info("info", "listing id", res.Id, "info", "successfully")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(res); err != nil {
		db.logger.Error("failed to encode response", "error", err)
	}
}

func (db dbStruct) UserListing(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestId := middleware.GetRequestId(ctx)
	userId, ok := middleware.GetUserIdFromMiddleWare(ctx)
	if !ok {
		db.logger.Error("error", "request id", requestId, "userId", "Correct user id not found")
		httpx.Error(w, http.StatusBadRequest, "Authorization issue", httpx.BadRequest())
		return
	}

	rows, err := db.db.QueryContext(ctx, `SELECT id, title, description, price, city, created_at 
	FROM listing WHERE user_id = $1`, userId)
	if err != nil {
		db.logger.Error("error", "request id", requestId, "error", err)
		httpx.Error(w, http.StatusInternalServerError, "Something went wrong", httpx.InternalServerError())
		return
	}
	defer rows.Close()
	var listByUser []listing
	for rows.Next() {
		var list listing
		err := rows.Scan(&list.Id, &list.Title, &list.Description, &list.Price, &list.City, &list.CreatedAt)
		if err != nil {
			db.logger.Error("error", "request id", requestId, "error", err)
			httpx.Error(w, http.StatusInternalServerError, "Something went wrong", httpx.InternalServerError())
			return
		}
		listByUser = append(listByUser, list)
	}
	if rows.Err() != nil {
		db.logger.Error("error", "request id", requestId, "error", err)
		httpx.Error(w, http.StatusInternalServerError, "Something went wrong", httpx.InternalServerError())
		return
	}
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusOK)
	if parseErr := json.NewEncoder(w).Encode(listByUser); parseErr != nil {
		db.logger.Error("failed to parse", "error", parseErr)
	}
}
