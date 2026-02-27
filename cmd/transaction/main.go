package main

import (
	"log"
	"net/http"

	"bengkel-backend/internal/transaction"
	"bengkel-backend/pkg/config"
	"bengkel-backend/pkg/database"
	"bengkel-backend/pkg/middleware"
)

const schema = `
CREATE TABLE IF NOT EXISTS transactions (
	id             SERIAL PRIMARY KEY,
	invoice_no     VARCHAR(100) UNIQUE NOT NULL,
	customer_id    INT,
	customer_name  VARCHAR(200) DEFAULT 'Umum',
	mechanic_id    INT,
	mechanic_name  VARCHAR(200) DEFAULT '-',
	total_amount   DECIMAL(15,2) NOT NULL,
	discount       DECIMAL(15,2) DEFAULT 0,
	payment_method VARCHAR(50) NOT NULL,
	status         VARCHAR(50) DEFAULT 'Selesai',
	created_at     TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS transaction_items (
	id             SERIAL PRIMARY KEY,
	transaction_id INT NOT NULL,
	item_type      VARCHAR(50) NOT NULL,
	item_id        INT NOT NULL,
	item_name      VARCHAR(255) DEFAULT '',
	quantity       INT NOT NULL,
	price          DECIMAL(15,2) NOT NULL,
	subtotal       DECIMAL(15,2) NOT NULL,
	FOREIGN KEY (transaction_id) REFERENCES transactions(id)
);
`

func main() {
	cfg := config.Load()
	cfg.Port = "8084"

	db := database.Connect(cfg.DSN())
	defer db.Close()

	wrapped := transaction.Init(db, cfg.CustomerURL, cfg.InventoryURL, cfg.JWTSecret)

	log.Printf("Transaction Service running on %s", cfg.Addr())
	if err := http.ListenAndServe(cfg.Addr(), wrapped); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
