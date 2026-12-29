package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/Subhrakanti2025/golang-olx-api/internal/config"
	"github.com/Subhrakanti2025/golang-olx-api/internal/db"
	"github.com/Subhrakanti2025/golang-olx-api/internal/handlers"
	"github.com/Subhrakanti2025/golang-olx-api/internal/middleware"
	"github.com/Subhrakanti2025/golang-olx-api/internal/storage"
	"github.com/Subhrakanti2025/golang-olx-api/internal/worker"
)

func main() {
	// 1. MARSHAL: Go Struct -> JSON ([]byte)
	// 2. UNMARSHAL: JSON ([]byte) -> Go Struct

	// "password":"Subhra@123" for all users

	// why w is not pointer and why r is pointer

	cfg := config.MustLoad()
	db, err := db.Connect(cfg.DatabaseUrl)
	if err != nil {
		log.Fatalf("DB is not connected: %v", err)
	}
	fmt.Println("Database connected")
	loggerHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelInfo,
	})
	logger := slog.New(loggerHandler)
	slog.SetDefault(logger)
	mux := http.NewServeMux()
	storageCfg := storage.StorageCfg{
		AccessKey:    cfg.AccessKey,
		AccessSecret: cfg.AccessSecret,
		BucketName:   cfg.BucketName,
		Region:       cfg.Region,
		Endpoint:     cfg.Endpoint,
	}
	storage, err := storage.StorageConfig(context.TODO(), storageCfg)
	if err != nil {
		log.Fatal("Storage not load")
	}
	lh := handlers.NewDbConstructor(db, logger, storage)
	usr := handlers.NewDbConstructorForAuth(db, logger, cfg.SecretKey)
	upload := handlers.NewDbConstructorForUpload(db, logger, storage)
	worker := worker.NewDbConstructorForWorker(db, logger, storage)
	go worker.Run(context.TODO())
	handler := middleware.RequestId(mux)
	authMiddleWare := middleware.AuthenticationMiddleware(logger, cfg.SecretKey)

	mux.HandleFunc("GET /healthz", handlers.Health)
	mux.HandleFunc("POST /register", usr.CreateUser)
	mux.HandleFunc("POST /login", usr.SignIn)
	mux.HandleFunc("GET /listing", lh.List)
	mux.Handle("DELETE /listing/{id}", authMiddleWare(http.HandlerFunc((lh.DeleteList))))
	mux.Handle("POST /listing", authMiddleWare(http.HandlerFunc(lh.CreateList)))
	mux.Handle("GET /user-listing", authMiddleWare(http.HandlerFunc(lh.UserListing)))
	mux.Handle("POST /upload", authMiddleWare(http.HandlerFunc(upload.UploadFile)))
	fmt.Println("Running...")

	srv := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}
	// err := http.ListenAndServe(":8000", mux)
	// err := srv.ListenAndServe()
	// if err != nil {
	// 	log.Fatal("Servered faild: %v", err)
	// }
	// shorthand of above
	log.Printf("Server is listinig... %v", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal("Servered faild: %v", err)
	}
}
