package main

import (
	"log"
	"net/http"

	"bengkel-backend/internal/inventory"
	"bengkel-backend/pkg/config"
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

func main() {
	cfg := config.Load()
	cfg.Port = "8082"

	db := database.Connect(cfg.DSN())
	defer db.Close()

	wrapped := inventory.Init(db, cfg.JWTSecret)

	log.Printf("Inventory Service running on %s", cfg.Addr())
	if err := http.ListenAndServe(cfg.Addr(), wrapped); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
