package main

import (
	"log"
	"net/http"
	"strings"

	"bengkel-backend/internal/gateway"
	"bengkel-backend/pkg/config"
	"bengkel-backend/pkg/middleware"
	"bengkel-backend/pkg/response"
)

func main() {
	cfg := config.Load()
	cfg.Port = "8080"

	routes := []gateway.RouteConfig{
		{PathPrefix: "/api/auth", TargetURL: cfg.AuthURL},
		{PathPrefix: "/api/products", TargetURL: cfg.InventoryURL},
		{PathPrefix: "/api/categories", TargetURL: cfg.InventoryURL},
		{PathPrefix: "/api/services", TargetURL: cfg.InventoryURL},
		{PathPrefix: "/api/customers", TargetURL: cfg.CustomerURL},
		{PathPrefix: "/api/mechanics", TargetURL: cfg.CustomerURL},
		{PathPrefix: "/api/transactions", TargetURL: cfg.TransactionURL},
		{PathPrefix: "/api/expenses", TargetURL: cfg.FinanceURL},
		{PathPrefix: "/api/reports", TargetURL: cfg.FinanceURL},
		{PathPrefix: "/api/dashboard", TargetURL: cfg.FinanceURL},
	}

	wrapped := gateway.Init(routes, nil, cfg.JWTSecret)

	log.Printf("API Gateway running on %s", cfg.Addr())
	log.Printf("Routes:")
	for _, r := range routes {
		log.Printf("  %s → %s", r.PathPrefix, r.TargetURL)
	}

	if err := http.ListenAndServe(cfg.Addr(), wrapped); err != nil {
		log.Fatalf("Gateway failed: %v", err)
	}
}
