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

	proxy := gateway.NewProxy(routes)

	// Middleware chain: Logging → CORS → Auth check → Proxy
	authMiddleware := middleware.Auth(cfg.JWTSecret)

	// Skip auth for login endpoint
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Public routes (no auth needed)
		if r.URL.Path == "/api/auth/login" || r.Method == http.MethodOptions {
			proxy.Handler().ServeHTTP(w, r)
			return
		}

		// Authenticate first
		authMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			path := r.URL.Path
			method := r.Method
			role := strings.ToUpper(middleware.GetRole(r))

			// 1. Finance & Dashboard: Admin or Kasir (Read-only)
			if strings.HasPrefix(path, "/api/expenses") || 
			   strings.HasPrefix(path, "/api/reports") || 
			   strings.HasPrefix(path, "/api/dashboard") {
				if method == http.MethodGet {
					if role != "ADMIN" && role != "KASIR" {
						response.Forbidden(w, "Akses dashboard/keuangan hanya untuk Admin atau Kasir")
						return
					}
				} else {
					if role != "ADMIN" {
						response.Forbidden(w, "Aksi ini hanya dapat dilakukan oleh Admin")
						return
					}
				}
			}

			// 2. Mechanics Management: Admin only for modifications, Admin/Kasir for list
			if strings.HasPrefix(path, "/api/mechanics") {
				if method != http.MethodGet {
					if role != "ADMIN" {
						response.Forbidden(w, "Aksi ini hanya dapat dilakukan oleh Admin")
						return
					}
				}
			}

			// 3. Inventory & Customer CRUD: Admin or Kasir only
			if (strings.HasPrefix(path, "/api/products") || 
				strings.HasPrefix(path, "/api/services") || 
				strings.HasPrefix(path, "/api/customers") ||
				strings.HasPrefix(path, "/api/transactions")) && 
				method != http.MethodGet {
				if role != "ADMIN" && role != "KASIR" {
					response.Forbidden(w, "Aksi ini hanya dapat dilakukan oleh Admin atau Kasir")
					return
				}
			}

			// Pass through to proxy
			proxy.Handler().ServeHTTP(w, r)
		})).ServeHTTP(w, r)
	})

	wrapped := middleware.Logging(middleware.CORS(handler))

	log.Printf("API Gateway running on %s", cfg.Addr())
	log.Printf("Routes:")
	for _, r := range routes {
		log.Printf("  %s → %s", r.PathPrefix, r.TargetURL)
	}

	if err := http.ListenAndServe(cfg.Addr(), wrapped); err != nil {
		log.Fatalf("Gateway failed: %v", err)
	}
}
