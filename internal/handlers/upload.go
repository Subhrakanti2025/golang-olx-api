package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"log/slog"
	"net/http"

	"github.com/Subhrakanti2025/golang-olx-api/internal/httpx"
	"github.com/Subhrakanti2025/golang-olx-api/internal/middleware"
	"github.com/Subhrakanti2025/golang-olx-api/internal/storage"
)

type dbStructForUpload struct {
	db      *sql.DB
	logger  *slog.Logger
	storage *storage.StoreClient
}

func NewDbConstructorForUpload(db *sql.DB, logger *slog.Logger, storage *storage.StoreClient) *dbStructForUpload {
	return &dbStructForUpload{
		db:      db,
		logger:  logger,
		storage: storage,
	}
}

func (db dbStructForUpload) UploadFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestId := middleware.GetRequestId(ctx)
	userId, ok := middleware.GetUserIdFromMiddleWare(ctx)
	if !ok {
		db.logger.Error("error", "request id", requestId, "error", "User id not found within context")
		httpx.Error(w, http.StatusBadRequest, "Something went wrong", httpx.InternalServerError())
		return
	}
	var userFilesDetails UserFiles

	err := json.NewDecoder(r.Body).Decode(&userFilesDetails)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Something went wrong", httpx.InternalServerError())
		db.logger.Error("error", "request id", requestId, "error", err)
		return
	}

	if len(userFilesDetails.Files) < 1 {
		httpx.Error(w, http.StatusBadRequest, "Input format is not correct", httpx.BadRequest())
		db.logger.Error("error", "request id", requestId, "error", "Input format is not correct")
		return
	}
	if len(userFilesDetails.Files) > MaxFiles {
		httpx.Error(w, http.StatusBadRequest, "Uploaded file will be within 10", httpx.BadRequest())
		db.logger.Error("error", "request id", requestId, "error", "Uploaded file will be within 10")
		return
	}

	uploads := []UploadFileResponse{}
	for _, v := range userFilesDetails.Files {
		_, ok := imageExtension[v.ContentType]
		if !ok {
			httpx.Error(w, http.StatusBadRequest, "File type not support", httpx.BadRequest())
			db.logger.Error("error", "request id", requestId, "error", "File type not support")
			return
		}
		if v.SizeBytes > fileSize {
			httpx.Error(w, http.StatusBadRequest, "File size is grater than 5mb", httpx.BadRequest())
			db.logger.Error("error", "request id", requestId, "error", "File size is grater than 5mb")
			return
		}

		key := generateUploadKey(userId, imageExtension[v.ContentType])
		preSignUrl, err := db.storage.GeneratorPreSignUrl(ctx, *db.storage, key, v.ContentType, PreSignUrlExpiry, v.SizeBytes)
		if err != nil {
			log.Fatal("Image processing fail")
		}
		uploads = append(uploads, UploadFileResponse{
			PreSignUrl: preSignUrl,
			ObjKey:     key,
		})
	}
	w.Header().Set("Content-Type", "application-json")
	w.WriteHeader(http.StatusAccepted)
	if err := json.NewEncoder(w).Encode(&uploads); err != nil {
		db.logger.Error("Error", "request id", requestId, "error", err)
		return
	}

}
