package finance

import (
	"database/sql"
	"log"
	"net/http"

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

func Init(db *sql.DB, transactionURL, inventoryURL, jwtSecret string) http.Handler {
	// Migrate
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

	repo := NewRepository(db)
	handler := NewHandler(repo, transactionURL, inventoryURL)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// RBAC: Finance/Dashboard GET is Admin/Kasir, others Admin only
	rbac := middleware.MethodRBAC([]string{"ADMIN", "KASIR"}, []string{"ADMIN"})

	// Auth
	auth := middleware.Auth(jwtSecret)

	return middleware.Logging(middleware.CORS(auth(rbac(mux))))
}
