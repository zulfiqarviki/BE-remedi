package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zulfiqarviki/BE-remedi/internal/handler"
	"github.com/zulfiqarviki/BE-remedi/internal/repository"
	"github.com/zulfiqarviki/BE-remedi/internal/service"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5433/toko_mini?sslmode=disable"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("gagal membuat pool database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("gagal terhubung ke database: %v", err)
	}

	repo := repository.NewStoreRepository(pool)
	svc := service.NewStoreService(repo)
	h := handler.NewStoreHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /products", h.GetProducts)
	mux.HandleFunc("GET /orders/{id}", h.GetOrderByID)
	mux.HandleFunc("POST /orders", h.CreateOrder)

	log.Printf("server berjalan di :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("server berhenti: %v", err)
	}
}
