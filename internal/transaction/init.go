package transaction

import (
	"database/sql"
	"log"
	"net/http"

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

func Init(db *sql.DB, customerURL, inventoryURL, jwtSecret string) http.Handler {
	// Migrate
	database.Migrate(db, schema)

	// Seed data
	var count int
	db.QueryRow("SELECT COUNT(*) FROM transactions").Scan(&count)
	if count == 0 {
		db.Exec(`
			INSERT INTO transactions (invoice_no, customer_name, total_amount, payment_method, status, created_at)
			VALUES 
			($1,$2,$3,$4,$5,$6), ($7,$8,$9,$10,$11,$12), ($13,$14,$15,$16,$17,$18), ($19,$20,$21,$22,$23,$24)
		`, 
		"INV-SEED-1", "Umum", 2500000, "Cash", "Selesai", "2026-01-15 10:00:00",
		"INV-SEED-2", "Umum", 4500000, "Cash", "Selesai", "2026-02-05 14:00:00",
		"INV-SEED-3", "Umum", 3500000, "Transfer", "Selesai", "2026-02-20 09:30:00",
		"INV-SEED-4", "Umum", 5500000, "QRIS", "Selesai", "2026-03-01 11:00:00")
		log.Println("Seeded default transaction data")
	}

	repo := NewRepository(db)
	svc := NewService(repo, customerURL, inventoryURL)
	handler := NewHandler(svc)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// RBAC: GET is Admin/Kasir, mod is Admin/Kasir
	rbac := middleware.MethodRBAC([]string{"ADMIN", "KASIR"}, []string{"ADMIN", "KASIR"})

	// Auth
	auth := middleware.Auth(jwtSecret)

	return middleware.Logging(middleware.CORS(auth(rbac(mux))))
}
