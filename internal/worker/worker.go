package worker

import (
	"database/sql"
	"fmt"
	"log/slog"

	"github.com/Subhrakanti2025/golang-olx-api/internal/storage"
)

type dbStruct struct {
	db      *sql.DB
	storage *storage.StoreClient
	logger  *slog.Logger
}

func NewDbConstructorForWorker(db *sql.DB, logger *slog.Logger, storage *storage.StoreClient) *dbStruct {
	return &dbStruct{
		db:      db,
		storage: storage,
		logger:  logger,
	}
}

func (db *dbStruct) Run() {
	for {
		fmt.Println("worker running...")

	}
}
