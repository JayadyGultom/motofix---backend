package main

import (
	"log"
	"net/http"
	"os"

	"bengkel-backend/internal/auth"
	"bengkel-backend/internal/customer"
	"bengkel-backend/internal/finance"
	"bengkel-backend/internal/gateway"
	"bengkel-backend/internal/inventory"
	"bengkel-backend/internal/transaction"
	"bengkel-backend/pkg/config"
	"bengkel-backend/pkg/database"
)

func main() {
	cfg := config.Load()
	
	// Railway provides PORT env
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	db := database.Connect(cfg.DSN())
	defer db.Close()

	// Initialize all services as in-process handlers
	handlers := map[string]http.Handler{
		"/api/auth":         auth.Init(db, cfg.JWTSecret),
		"/api/customers":    customer.Init(db, cfg.JWTSecret),
		"/api/mechanics":    customer.Init(db, cfg.JWTSecret),
		"/api/products":     inventory.Init(db, cfg.JWTSecret),
		"/api/categories":   inventory.Init(db, cfg.JWTSecret),
		"/api/services":     inventory.Init(db, cfg.JWTSecret),
		"/api/expenses":     finance.Init(db, cfg.TransactionURL, cfg.InventoryURL, cfg.JWTSecret),
		"/api/reports":      finance.Init(db, cfg.TransactionURL, cfg.InventoryURL, cfg.JWTSecret),
		"/api/dashboard":    finance.Init(db, cfg.TransactionURL, cfg.InventoryURL, cfg.JWTSecret),
		"/api/transactions": transaction.Init(db, cfg.CustomerURL, cfg.InventoryURL, cfg.JWTSecret),
	}

	// For Monolith, we use localhost for internal communication (if services still call each other via HTTP)
	// Actually, in a true monolith, they'd call each other's services directly, but to minimize changes,
	// we still use the URLs but they point to this same process.
	selfURL := "http://localhost:" + port
	cfg.AuthURL = selfURL
	cfg.CustomerURL = selfURL
	cfg.InventoryURL = selfURL
	cfg.TransactionURL = selfURL
	cfg.FinanceURL = selfURL

	// Initialize Gateway with in-process handlers
	wrapped := gateway.Init(nil, handlers, cfg.JWTSecret)

	log.Printf("Monolith Backend running on port %s", port)
	if err := http.ListenAndServe(":"+port, wrapped); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
