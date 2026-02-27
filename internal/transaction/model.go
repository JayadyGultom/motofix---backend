package transaction

import "time"

type Transaction struct {
	ID            int64     `json:"id"`
	InvoiceNo     string    `json:"invoice_no"`
	CustomerID    *int64    `json:"customer_id"`
	CustomerName  string    `json:"customer_name"`
	MechanicID    *int64    `json:"mechanic_id"`
	MechanicName  string    `json:"mechanic_name"`
	TotalAmount   float64   `json:"total_amount"`
	Discount      float64   `json:"discount"`
	PaymentMethod string    `json:"payment_method"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

type TransactionItem struct {
	ID            int64   `json:"id"`
	TransactionID int64   `json:"transaction_id"`
	ItemType      string  `json:"item_type"` // "product" or "service"
	ItemID        int64   `json:"item_id"`
	ItemName      string  `json:"item_name"`
	Quantity      int     `json:"quantity"`
	Price         float64 `json:"price"`
	Subtotal      float64 `json:"subtotal"`
}

type TransactionDetail struct {
	Transaction
	Items []TransactionItem `json:"items"`
}

type CreateTransactionRequest struct {
	CustomerID    *int64              `json:"customer_id"`
	MechanicID    *int64              `json:"mechanic_id"`
	Items         []TransactionItemIn `json:"items"`
	TotalAmount   float64             `json:"total_amount"`
	Discount      float64             `json:"discount"`
	PaymentMethod string              `json:"payment_method"`
}

type TransactionItemIn struct {
	ID       int64   `json:"id"`
	Type     string  `json:"type"`
	Name     string  `json:"name"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
	Subtotal float64 `json:"subtotal"`
}

type CreateTransactionResponse struct {
	ID        int64  `json:"id"`
	InvoiceNo string `json:"invoice_no"`
}

// Inter-service response types
type CustomerInfo struct {
	Success bool `json:"success"`
	Data    struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	} `json:"data"`
}

type MechanicInfo struct {
	Success bool `json:"success"`
	Data    struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	} `json:"data"`
}
