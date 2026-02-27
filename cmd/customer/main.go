package main

import (
	"log"
	"net/http"

	"bengkel-backend/internal/customer"
	"bengkel-backend/pkg/config"
	"bengkel-backend/pkg/database"
	"bengkel-backend/pkg/middleware"
)

func main() {
	cfg := config.Load()
	cfg.Port = "8083"

	db := database.Connect(cfg.DSN())
	defer db.Close()

	wrapped := customer.Init(db, cfg.JWTSecret)

	log.Printf("Customer Service running on %s", cfg.Addr())
	if err := http.ListenAndServe(cfg.Addr(), wrapped); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
