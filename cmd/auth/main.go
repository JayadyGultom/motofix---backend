package main

import (
	"log"
	"net/http"

	"bengkel-backend/internal/auth"
	"bengkel-backend/pkg/config"
	"bengkel-backend/pkg/database"
	"bengkel-backend/pkg/middleware"
)

const schema = `
CREATE TABLE IF NOT EXISTS users (
	id         SERIAL PRIMARY KEY,
	username   VARCHAR(100) UNIQUE NOT NULL,
	password   VARCHAR(255) NOT NULL,
	role       VARCHAR(50) NOT NULL,
	name       VARCHAR(200) NOT NULL,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
`

func main() {
	cfg := config.Load()
	cfg.Port = "8081"

	db := database.Connect(cfg.DSN())
	defer db.Close()
	database.Migrate(db, schema)

	// Seed default admin
	var count int
	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if count == 0 {
		db.Exec("INSERT INTO users (username, password, role, name) VALUES ($1, $2, $3, $4)",
			"admin", "admin123", "admin", "Administrator")
		db.Exec("INSERT INTO users (username, password, role, name) VALUES ($1, $2, $3, $4)",
			"kasir", "kasir123", "kasir", "Kasir Utama")
		db.Exec("INSERT INTO users (username, password, role, name) VALUES ($1, $2, $3, $4)",
			"mekanik", "mekanik123", "mekanik", "Agus Santoso")
		log.Println("Seeded default users")
	}

	repo := auth.NewRepository(db)
	svc := auth.NewService(repo, cfg.JWTSecret)
	handler := auth.NewHandler(svc)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	wrapped := middleware.Logging(middleware.CORS(mux))

	log.Printf("Auth Service running on %s", cfg.Addr())
	if err := http.ListenAndServe(cfg.Addr(), wrapped); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
