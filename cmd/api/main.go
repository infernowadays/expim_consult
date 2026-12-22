package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"expim/internal/adapters/httpapi"
	"expim/internal/adapters/postgres"
	"expim/internal/adapters/stubs"
	"expim/internal/analytics"
	"expim/internal/demo"
	"expim/migrations"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL is required")
	}
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err = migrations.Apply(ctx, db); err != nil {
		log.Fatal(err)
	}
	if os.Getenv("EXPIM_DEMO") == "true" {
		if err = demo.Seed(ctx, db); err != nil {
			log.Fatalf("seed demo: %v", err)
		}
	}
	cancel()
	store := postgres.Store{DB: db}
	api := httpapi.API{
		Inventory: store,
		Ping:      db.Ping,
		Analytics: analytics.Service{Reader: store},
		Revision:  store.Revision,
		Examples:  stubs.Catalog(),
	}
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	srv := http.Server{
		Addr:              addr,
		Handler:           api.Handler("frontend/dist"),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("EXPIM listening on %s", addr)
	log.Fatal(srv.ListenAndServe())
}
