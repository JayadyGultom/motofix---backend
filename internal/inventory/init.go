package inventory

import (
	"database/sql"
	"log"
	"net/http"

	"bengkel-backend/pkg/database"
	"bengkel-backend/pkg/middleware"
)

const schema = `
CREATE TABLE IF NOT EXISTS categories (
	id   SERIAL PRIMARY KEY,
	name VARCHAR(200) UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS products (
	id          SERIAL PRIMARY KEY,
	code        VARCHAR(50) UNIQUE NOT NULL,
	name        VARCHAR(255) NOT NULL,
	category_id INT,
	buy_price   DECIMAL(15,2) NOT NULL,
	sell_price  DECIMAL(15,2) NOT NULL,
	stock       INT NOT NULL DEFAULT 0,
	min_stock   INT NOT NULL DEFAULT 0,
	created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (category_id) REFERENCES categories(id)
);

CREATE TABLE IF NOT EXISTS services (
	id    SERIAL PRIMARY KEY,
	name  VARCHAR(255) NOT NULL,
	price DECIMAL(15,2) NOT NULL
);
`

func Init(db *sql.DB, jwtSecret string) http.Handler {
	// Migrate
	database.Migrate(db, schema)

	// Seed data
	var count int
	db.QueryRow("SELECT COUNT(*) FROM categories").Scan(&count)
	if count == 0 {
		db.Exec("INSERT INTO categories (name) VALUES ($1)", "Oli")
		db.Exec("INSERT INTO categories (name) VALUES ($1)", "Ban")
		db.Exec("INSERT INTO categories (name) VALUES ($1)", "Sparepart")

		db.Exec(`INSERT INTO products (code, name, category_id, buy_price, sell_price, stock, min_stock) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			"OLI-001", "Oli Mesin Motul 10W-40", 1, 65000, 85000, 3, 5)
		db.Exec(`INSERT INTO products (code, name, category_id, buy_price, sell_price, stock, min_stock) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			"SPR-001", "Kampas Rem Depan Vario", 3, 30000, 45000, 2, 10)
		db.Exec(`INSERT INTO products (code, name, category_id, buy_price, sell_price, stock, min_stock) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			"BAN-001", "Ban Luar IRC 80/90-14", 2, 160000, 210000, 12, 5)
		db.Exec(`INSERT INTO products (code, name, category_id, buy_price, sell_price, stock, min_stock) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			"SPR-002", "Busi NGK C7HSA", 3, 8000, 15000, 25, 10)

		db.Exec("INSERT INTO services (name, price) VALUES ($1, $2)", "Servis Ringan", 50000)
		db.Exec("INSERT INTO services (name, price) VALUES ($1, $2)", "Ganti Oli", 15000)
		db.Exec("INSERT INTO services (name, price) VALUES ($1, $2)", "Tune Up Mesin", 100000)

		log.Println("Seeded default inventory data")
	}

	repo := NewRepository(db)
	handler := NewHandler(repo)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// RBAC: GET is anyone authenticated, mod is Admin/Kasir
	rbac := middleware.MethodRBAC([]string{"ADMIN", "KASIR", "MEKANIK"}, []string{"ADMIN", "KASIR"})

	// Auth
	auth := middleware.Auth(jwtSecret)

	return middleware.Logging(middleware.CORS(auth(rbac(mux))))
}
