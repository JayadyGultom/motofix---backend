package inventory

import "time"

type Category struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Product struct {
	ID           int64     `json:"id"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	CategoryID   int64     `json:"category_id"`
	CategoryName string    `json:"category_name,omitempty"`
	BuyPrice     float64   `json:"buy_price"`
	SellPrice    float64   `json:"sell_price"`
	Stock        int       `json:"stock"`
	MinStock     int       `json:"min_stock"`
	CreatedAt    time.Time `json:"created_at"`
}

type ServiceItem struct {
	ID    int64   `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type CreateProductRequest struct {
	Code       string  `json:"code"`
	Name       string  `json:"name"`
	CategoryID int64   `json:"category_id"`
	BuyPrice   float64 `json:"buy_price"`
	SellPrice  float64 `json:"sell_price"`
	Stock      int     `json:"stock"`
	MinStock   int     `json:"min_stock"`
}

type StockAdjustRequest struct {
	Quantity int `json:"quantity"`
}

type CreateServiceRequest struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}
