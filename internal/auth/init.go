package auth

import (
	"database/sql"
	"log"
	"net/http"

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

func Init(db *sql.DB, jwtSecret string) http.Handler {
	// Migrate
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

	repo := NewRepository(db)
	svc := NewService(repo, jwtSecret)
	handler := NewHandler(svc)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	return middleware.Logging(middleware.CORS(mux))
}
