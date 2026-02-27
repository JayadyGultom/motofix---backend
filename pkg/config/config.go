package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type ServiceConfig struct {
	Port            string
	DatabaseURL     string
	JWTSecret       string
	GatewayURL      string
	AuthURL         string
	InventoryURL    string
	CustomerURL     string
	TransactionURL  string
	FinanceURL      string
}

func Load() *ServiceConfig {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading from environment variables")
	}

	dbURL := os.Getenv("DATABASE_URL")

	return &ServiceConfig{
		Port:           getEnv("PORT", "8080"),
		DatabaseURL:    dbURL,
		JWTSecret:      getEnv("JWT_SECRET", "motofix-secret-key-2026"),
		GatewayURL:     getEnv("GATEWAY_URL", "http://localhost:8080"),
		AuthURL:        getEnv("AUTH_URL", "http://localhost:8081"),
		InventoryURL:   getEnv("INVENTORY_URL", "http://localhost:8082"),
		CustomerURL:    getEnv("CUSTOMER_URL", "http://localhost:8083"),
		TransactionURL: getEnv("TRANSACTION_URL", "http://localhost:8084"),
		FinanceURL:     getEnv("FINANCE_URL", "http://localhost:8085"),
	}
}

// DSN returns the PostgreSQL Data Source Name.
func (c *ServiceConfig) DSN() string {
	if c.DatabaseURL == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}
	return c.DatabaseURL
}

func (c *ServiceConfig) Addr() string {
	return fmt.Sprintf(":%s", c.Port)
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
