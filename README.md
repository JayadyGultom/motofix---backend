# Bengkel Backend - MotoFix

Microservices-based backend for workshop management system.

## Prerequisites
- Go 1.24+
- PostgreSQL (Supabase)

## Setup
1. Clone the repository.
2. Create a `.env` file based on `.env.example`:
   ```env
   PORT=8080
   DATABASE_URL=postgresql://user:password@host:port/dbname?sslmode=require
   JWT_SECRET=your-secret-key
   ```
3. Run services individually:
   ```bash
   go run ./cmd/auth
   go run ./cmd/customer
   # etc.
   ```

## Microservices
- **Gateway**: Entry point for all requests.
- **Auth**: User management and authentication.
- **Customer**: Manage customers and mechanics.
- **Inventory**: Manage parts and services.
- **Transaction**: Invoicing and sales.
- **Finance**: Expense tracking.
