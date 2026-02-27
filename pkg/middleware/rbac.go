package middleware

import (
	"net/http"
	"strings"

	"bengkel-backend/pkg/response"
)

func RBAC(adminOnly bool, adminOrKasir bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodOptions {
				next.ServeHTTP(w, r)
				return
			}

			role := strings.ToUpper(GetRole(r))

			if adminOnly && role != "ADMIN" {
				response.Forbidden(w, "Aksi ini hanya dapat dilakukan oleh Admin")
				return
			}

			if adminOrKasir && role != "ADMIN" && role != "KASIR" {
				response.Forbidden(w, "Akses ini hanya untuk Admin atau Kasir")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// MethodRBAC allows specific roles based on HTTP method
func MethodRBAC(readRoles []string, writeRoles []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodOptions {
				next.ServeHTTP(w, r)
				return
			}

			role := strings.ToUpper(GetRole(r))

			if r.Method == http.MethodGet {
				if !contains(readRoles, role) {
					response.Forbidden(w, "Anda tidak memiliki akses baca untuk fitur ini")
					return
				}
			} else {
				if !contains(writeRoles, role) {
					response.Forbidden(w, "Anda tidak memiliki akses modifikasi untuk fitur ini")
					return
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}

func contains(slice []string, val string) bool {
	for _, s := range slice {
		if strings.ToUpper(s) == val {
			return true
		}
	}
	return false
}
