package customer

import (
	"database/sql"
	"log"
	"net/http"

	"bengkel-backend/pkg/database"
	"bengkel-backend/pkg/middleware"
)

const schema = `
CREATE TABLE IF NOT EXISTS customers (
	id           SERIAL PRIMARY KEY,
	name         VARCHAR(200) NOT NULL,
	phone        VARCHAR(50),
	address      TEXT,
	last_service TIMESTAMP,
	created_at   TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS mechanics (
	id              SERIAL PRIMARY KEY,
	name            VARCHAR(200) NOT NULL,
	phone           VARCHAR(50),
	role            VARCHAR(100) DEFAULT 'Mekanik',
	specialty       VARCHAR(200) DEFAULT '',
	commission_rate DECIMAL(5,2) DEFAULT 0,
	rating          DECIMAL(3,1) DEFAULT 0,
	total_jobs      INT DEFAULT 0,
	status          VARCHAR(50) DEFAULT 'Active',
	created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
`

func Init(db *sql.DB, jwtSecret string) http.Handler {
	// Migrate
	database.Migrate(db, schema)

	// Seed data
	var count int
	db.QueryRow("SELECT COUNT(*) FROM customers").Scan(&count)
	if count == 0 {
		db.Exec("INSERT INTO customers (name, phone, address) VALUES ($1, $2, $3)", "Budi Santoso", "0812-3456-7890", "Jl. Merdeka No. 12")
		db.Exec("INSERT INTO customers (name, phone, address) VALUES ($1, $2, $3)", "Siti Aminah", "0856-7890-1234", "Perum Indah Blok C")
		db.Exec("INSERT INTO customers (name, phone, address) VALUES ($1, $2, $3)", "Andi Wijaya", "0813-9012-3456", "Jl. Sudirman Gg. 5")
		db.Exec("INSERT INTO customers (name, phone, address) VALUES ($1, $2, $3)", "Rina Pratama", "0877-3456-7890", "Apartemen Green View")
		db.Exec("INSERT INTO customers (name, phone, address) VALUES ($1, $2, $3)", "Eko Susilo", "0812-7890-1234", "Jl. Thamrin No. 45")

		db.Exec(`INSERT INTO mechanics (name, phone, role, specialty, commission_rate, rating, total_jobs) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			"Agus Santoso", "0812-1111-1111", "Senior Mekanik", "Mesin Berat", 10, 4.9, 156)
		db.Exec(`INSERT INTO mechanics (name, phone, role, specialty, commission_rate, rating, total_jobs) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			"Dedi Kurniawan", "0812-2222-2222", "Mekanik", "Kelisitikan", 8, 4.7, 89)
		db.Exec(`INSERT INTO mechanics (name, phone, role, specialty, commission_rate, rating, total_jobs) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			"Rahmat Hidayat", "0812-3333-3333", "Junior Mekanik", "Servis Ringan", 5, 4.5, 42)
		db.Exec(`INSERT INTO mechanics (name, phone, role, specialty, commission_rate, rating, total_jobs) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			"Iwan Setiawan", "0812-4444-4444", "Mekanik", "CVT & Matic", 8, 4.8, 112)

		log.Println("Seeded default customer & mechanic data")
	}

	repo := NewRepository(db)
	handler := NewHandler(repo)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// RBAC
	rbac := middleware.MethodRBAC([]string{"ADMIN", "KASIR", "MEKANIK"}, []string{"ADMIN", "KASIR"})

	// Auth
	auth := middleware.Auth(jwtSecret)

	return middleware.Logging(middleware.CORS(auth(rbac(mux))))
}
