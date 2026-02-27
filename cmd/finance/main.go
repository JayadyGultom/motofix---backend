package main

import (
	"log"
	"net/http"

	"bengkel-backend/internal/finance"
	"bengkel-backend/pkg/config"
	"bengkel-backend/pkg/database"
	"bengkel-backend/pkg/middleware"
)

const schema = `
CREATE TABLE IF NOT EXISTS expenses (
	id          SERIAL PRIMARY KEY,
	description VARCHAR(500) NOT NULL,
	amount      DECIMAL(15,2) NOT NULL,
	category    VARCHAR(200) DEFAULT '',
	created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
`

func main() {
	cfg := config.Load()
	cfg.Port = "8085"

	db := database.Connect(cfg.DSN())
	defer db.Close()
	database.Migrate(db, schema)

	// Seed data
	var count int
	db.QueryRow("SELECT COUNT(*) FROM expenses").Scan(&count)
	if count == 0 {
		db.Exec("INSERT INTO expenses (description, amount, category) VALUES ($1, $2, $3)",
			"Beli Oli Motul 12btl", 850000, "Stok Barang")
		db.Exec("INSERT INTO expenses (description, amount, category) VALUES ($1, $2, $3)",
			"Listrik & Air", 50000, "Operasional")
		log.Println("Seeded default expense data")
	}

	repo := finance.NewRepository(db)
	handler := finance.NewHandler(repo, cfg.TransactionURL, cfg.InventoryURL)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	wrapped := middleware.Logging(middleware.CORS(mux))

	log.Printf("Finance Service running on %s", cfg.Addr())
	if err := http.ListenAndServe(cfg.Addr(), wrapped); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
