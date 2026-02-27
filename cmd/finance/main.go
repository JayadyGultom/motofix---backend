package main

import (
	"log"
	"net/http"

	"bengkel-backend/internal/finance"
	"bengkel-backend/pkg/config"
	"bengkel-backend/pkg/database"
	"bengkel-backend/pkg/middleware"
)

func main() {
	cfg := config.Load()
	cfg.Port = "8085"

	db := database.Connect(cfg.DSN())
	defer db.Close()

	wrapped := finance.Init(db, cfg.TransactionURL, cfg.InventoryURL)

	log.Printf("Finance Service running on %s", cfg.Addr())
	if err := http.ListenAndServe(cfg.Addr(), wrapped); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
