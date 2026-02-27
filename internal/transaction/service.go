package transaction

import (
	"fmt"
	"log"
	"time"

	"bengkel-backend/pkg/httpclient"
)

type Service struct {
	repo        *Repository
	customerURL string
	inventoryURL string
}

func NewService(repo *Repository, customerURL, inventoryURL string) *Service {
	return &Service{
		repo:         repo,
		customerURL:  customerURL,
		inventoryURL: inventoryURL,
	}
}

func (s *Service) CreateTransaction(req CreateTransactionRequest) (*CreateTransactionResponse, error) {
	invoiceNo := fmt.Sprintf("INV-%d", time.Now().UnixMilli())

	// Resolve customer name
	customerName := "Umum"
	if req.CustomerID != nil && *req.CustomerID > 0 {
		var info CustomerInfo
		err := httpclient.Get(fmt.Sprintf("%s/api/customers/%d", s.customerURL, *req.CustomerID), &info)
		if err == nil && info.Success {
			customerName = info.Data.Name
		}
	}

	// Resolve mechanic name
	mechanicName := "-"
	if req.MechanicID != nil && *req.MechanicID > 0 {
		var info MechanicInfo
		err := httpclient.Get(fmt.Sprintf("%s/api/mechanics/%d", s.customerURL, *req.MechanicID), &info)
		if err == nil && info.Success {
			mechanicName = info.Data.Name
		}
	}

	t := &Transaction{
		InvoiceNo:     invoiceNo,
		CustomerID:    req.CustomerID,
		CustomerName:  customerName,
		MechanicID:    req.MechanicID,
		MechanicName:  mechanicName,
		TotalAmount:   req.TotalAmount,
		Discount:      req.Discount,
		PaymentMethod: req.PaymentMethod,
		Status:        "Selesai",
	}

	var items []TransactionItem
	for _, in := range req.Items {
		items = append(items, TransactionItem{
			ItemType: in.Type,
			ItemID:   in.ID,
			ItemName: in.Name,
			Quantity: in.Quantity,
			Price:    in.Price,
			Subtotal: in.Subtotal,
		})
	}

	id, err := s.repo.Create(t, items)
	if err != nil {
		return nil, fmt.Errorf("create transaction: %w", err)
	}

	// Side effects (fire-and-forget, log errors)
	go s.postTransactionEffects(req)

	return &CreateTransactionResponse{
		ID:        id,
		InvoiceNo: invoiceNo,
	}, nil
}

func (s *Service) postTransactionEffects(req CreateTransactionRequest) {
	// Deduct stock for product items
	for _, item := range req.Items {
		if item.Type == "product" {
			err := httpclient.Patch(
				fmt.Sprintf("%s/api/products/%d/stock", s.inventoryURL, item.ID),
				map[string]int{"quantity": item.Quantity},
			)
			if err != nil {
				log.Printf("WARN: Failed to deduct stock for product %d: %v", item.ID, err)
			}
		}
	}

	// Update customer's last_service
	if req.CustomerID != nil && *req.CustomerID > 0 {
		err := httpclient.Patch(
			fmt.Sprintf("%s/api/customers/%d/last-service", s.customerURL, *req.CustomerID),
			nil,
		)
		if err != nil {
			log.Printf("WARN: Failed to update customer last service: %v", err)
		}
	}

	// Increment mechanic jobs
	if req.MechanicID != nil && *req.MechanicID > 0 {
		err := httpclient.Patch(
			fmt.Sprintf("%s/api/mechanics/%d/jobs", s.customerURL, *req.MechanicID),
			nil,
		)
		if err != nil {
			log.Printf("WARN: Failed to increment mechanic jobs: %v", err)
		}
	}
}

func (s *Service) List() ([]Transaction, error) {
	return s.repo.List()
}

func (s *Service) GetByID(id int64) (*TransactionDetail, error) {
	return s.repo.GetByID(id)
}

func (s *Service) TodayCount() (int, error) {
	return s.repo.TodayCount()
}

func (s *Service) TodayIncome() (float64, error) {
	return s.repo.TodayIncome()
}

func (s *Service) MonthlyIncome(year int) ([]MonthlyData, error) {
	return s.repo.MonthlyIncome(year)
}

func (s *Service) IncomeBetween(start, end string) (float64, error) {
	return s.repo.IncomeBetween(start, end)
}
