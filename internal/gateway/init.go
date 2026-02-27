package gateway

import (
	"net/http"
	"strings"

	"bengkel-backend/pkg/middleware"
	"bengkel-backend/pkg/response"
)

func Init(routes []RouteConfig, inProcessHandlers map[string]http.Handler, jwtSecret string) http.Handler {
	proxy := NewProxy(routes)
	for prefix, handler := range inProcessHandlers {
		proxy.RegisterHandler(prefix, handler)
	}
	authMiddleware := middleware.Auth(jwtSecret)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Public routes
		if r.URL.Path == "/api/auth/login" || r.Method == http.MethodOptions {
			proxy.Serve(w, r)
			return
		}

		// Authenticate
		authMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			path := r.URL.Path
			method := r.Method
			role := strings.ToUpper(middleware.GetRole(r))

			// RBAC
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

			if strings.HasPrefix(path, "/api/mechanics") {
				if method != http.MethodGet {
					if role != "ADMIN" {
						response.Forbidden(w, "Aksi ini hanya dapat dilakukan oleh Admin")
						return
					}
				}
			}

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

			proxy.Serve(w, r)
		})).ServeHTTP(w, r)
	})

	return middleware.Logging(middleware.CORS(handler))
}
