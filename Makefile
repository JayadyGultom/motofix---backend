.PHONY: build-all run-all clean

# ── Build ────────────────────────────────────────────
build-all:
	@echo "Building all services..."
	go build -o bin/gateway.exe    ./cmd/gateway
	go build -o bin/auth.exe       ./cmd/auth
	go build -o bin/inventory.exe  ./cmd/inventory
	go build -o bin/customer.exe   ./cmd/customer
	go build -o bin/transaction.exe ./cmd/transaction
	go build -o bin/finance.exe    ./cmd/finance
	@echo "All services built successfully!"

build-gateway:
	go build -o bin/gateway.exe ./cmd/gateway

build-auth:
	go build -o bin/auth.exe ./cmd/auth

build-inventory:
	go build -o bin/inventory.exe ./cmd/inventory

build-customer:
	go build -o bin/customer.exe ./cmd/customer

build-transaction:
	go build -o bin/transaction.exe ./cmd/transaction

build-finance:
	go build -o bin/finance.exe ./cmd/finance

# ── Run (Development) ───────────────────────────────
run-auth:
	go run ./cmd/auth

run-inventory:
	go run ./cmd/inventory

run-customer:
	go run ./cmd/customer

run-transaction:
	go run ./cmd/transaction

run-finance:
	go run ./cmd/finance

run-gateway:
	go run ./cmd/gateway

# ── Run All (PowerShell) ────────────────────────────
run-all:
	@echo "Starting all services..."
	@echo "Run each in a separate terminal:"
	@echo "  make run-auth"
	@echo "  make run-inventory"
	@echo "  make run-customer"
	@echo "  make run-transaction"
	@echo "  make run-finance"
	@echo "  make run-gateway"

# ── MySQL Setup ──────────────────────────────────────
db-create:
	@echo "Creating MySQL databases..."
	mysql -u root -e "CREATE DATABASE IF NOT EXISTS motofix_auth;"
	mysql -u root -e "CREATE DATABASE IF NOT EXISTS motofix_inventory;"
	mysql -u root -e "CREATE DATABASE IF NOT EXISTS motofix_customer;"
	mysql -u root -e "CREATE DATABASE IF NOT EXISTS motofix_transaction;"
	mysql -u root -e "CREATE DATABASE IF NOT EXISTS motofix_finance;"
	@echo "All databases created!"

# ── Clean ────────────────────────────────────────────
clean:
	@if exist bin rmdir /s /q bin
	@echo "Cleaned build artifacts"

# ── Test ─────────────────────────────────────────────
test:
	go test ./... -v

# ── Lint ─────────────────────────────────────────────
lint:
	go vet ./...
