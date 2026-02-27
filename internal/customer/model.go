package customer

import "time"

type Customer struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Phone       string     `json:"phone"`
	Address     string     `json:"address"`
	LastService *time.Time `json:"last_service,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type Mechanic struct {
	ID             int64     `json:"id"`
	Name           string    `json:"name"`
	Phone          string    `json:"phone"`
	Role           string    `json:"role"`
	Specialty      string    `json:"specialty"`
	CommissionRate float64   `json:"commission_rate"`
	Rating         float64   `json:"rating"`
	TotalJobs      int       `json:"total_jobs"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

type CreateCustomerRequest struct {
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Address string `json:"address"`
}

type CreateMechanicRequest struct {
	Name           string  `json:"name"`
	Phone          string  `json:"phone"`
	Role           string  `json:"role"`
	Specialty      string  `json:"specialty"`
	CommissionRate float64 `json:"commission_rate"`
}
