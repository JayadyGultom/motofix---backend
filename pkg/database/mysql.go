package database

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

// Connect opens a PostgreSQL connection pool with production-ready settings.
func Connect(dsn string) *sql.DB {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}

	// Connection pool best practices
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	log.Println("Connected to PostgreSQL database")
	return db
}

// Migrate runs the given schema DDL against the database.
func Migrate(db *sql.DB, schema string) {
	if _, err := db.Exec(schema); err != nil {
		log.Fatalf("Failed to run migration: %v", err)
	}
	log.Println("Database migration completed")
}
