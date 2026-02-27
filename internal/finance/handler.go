package finance

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"bengkel-backend/pkg/httpclient"
	"bengkel-backend/pkg/response"
)

type Handler struct {
	repo           *Repository
	transactionURL string
	inventoryURL   string
}

func NewHandler(repo *Repository, transactionURL, inventoryURL string) *Handler {
	return &Handler{
		repo:           repo,
		transactionURL: transactionURL,
		inventoryURL:   inventoryURL,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/expenses", h.ListExpenses)
	mux.HandleFunc("POST /api/expenses", h.CreateExpense)
	mux.HandleFunc("PUT /api/expenses/{id}", h.UpdateExpense)
	mux.HandleFunc("DELETE /api/expenses/{id}", h.DeleteExpense)

	mux.HandleFunc("GET /api/reports/profit-loss", h.ProfitLoss)
	mux.HandleFunc("GET /api/dashboard/stats", h.DashboardStats)
	mux.HandleFunc("GET /api/dashboard/charts", h.DashboardCharts)
}

func (h *Handler) ListExpenses(w http.ResponseWriter, r *http.Request) {
	expenses, err := h.repo.ListExpenses()
	if err != nil {
		response.InternalError(w, "Failed to fetch expenses")
		return
	}
	response.OK(w, expenses)
}

func (h *Handler) CreateExpense(w http.ResponseWriter, r *http.Request) {
	var req CreateExpenseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	id, err := h.repo.CreateExpense(req)
	if err != nil {
		response.InternalError(w, "Failed to create expense")
		return
	}
	response.Created(w, map[string]int64{"id": id})
}

func (h *Handler) UpdateExpense(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "Invalid expense ID")
		return
	}
	var req CreateExpenseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	if err := h.repo.UpdateExpense(id, req); err != nil {
		response.InternalError(w, "Failed to update expense")
		return
	}
	response.OK(w, map[string]bool{"success": true})
}

func (h *Handler) DeleteExpense(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "Invalid expense ID")
		return
	}
	if err := h.repo.DeleteExpense(id); err != nil {
		response.InternalError(w, "Failed to delete expense")
		return
	}
	response.OK(w, map[string]bool{"success": true})
}

func (h *Handler) DashboardStats(w http.ResponseWriter, r *http.Request) {
	stats := DashboardStats{}

	// Local: expense today
	expenseToday, err := h.repo.TodayExpenseTotal()
	if err != nil {
		log.Printf("WARN: Failed to get today expenses: %v", err)
	}
	stats.ExpenseToday = expenseToday

	// Remote: income today from Transaction Service
	type incomeResp struct {
		Success bool `json:"success"`
		Data    struct {
			Total float64 `json:"total"`
		} `json:"data"`
	}
	var ir incomeResp
	if err := httpclient.Get(fmt.Sprintf("%s/api/transactions/today/income", h.transactionURL), &ir); err != nil {
		log.Printf("WARN: Failed to get today income: %v", err)
	} else {
		stats.IncomeToday = ir.Data.Total
	}

	// Remote: transaction count today
	type countResp struct {
		Success bool `json:"success"`
		Data    struct {
			Count int `json:"count"`
		} `json:"data"`
	}
	var cr countResp
	if err := httpclient.Get(fmt.Sprintf("%s/api/transactions/today/count", h.transactionURL), &cr); err != nil {
		log.Printf("WARN: Failed to get transaction count: %v", err)
	} else {
		stats.TransactionsToday = cr.Data.Count
	}

	// Remote: low stock count from Inventory Service
	var lsr countResp
	if err := httpclient.Get(fmt.Sprintf("%s/api/products/low-stock/count", h.inventoryURL), &lsr); err != nil {
		log.Printf("WARN: Failed to get low stock count: %v", err)
	} else {
		stats.LowStockCount = lsr.Data.Count
	}

	response.OK(w, stats)
}

func (h *Handler) DashboardCharts(w http.ResponseWriter, r *http.Request) {
	year := time.Now().Year()
	yearStr := fmt.Sprintf("%d", year)

	// Get monthly expenses (local)
	monthlyExpenses, err := h.repo.MonthlyExpenses(yearStr)
	if err != nil {
		log.Printf("WARN: Failed to get monthly expenses: %v", err)
		monthlyExpenses = make(map[string]float64)
	}

	// Get monthly income from Transaction Service
	type monthlyResp struct {
		Success bool `json:"success"`
		Data    []struct {
			Name   string  `json:"name"`
			Income float64 `json:"income"`
		} `json:"data"`
	}
	var mr monthlyResp
	if err := httpclient.Get(fmt.Sprintf("%s/api/transactions/monthly?year=%d", h.transactionURL, year), &mr); err != nil {
		log.Printf("WARN: Failed to get monthly income: %v", err)
	}

	months := []string{"01", "02", "03", "04", "05", "06", "07", "08", "09", "10", "11", "12"}
	monthNames := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

	var charts []ChartData
	incomeMap := make(map[string]float64)
	if mr.Data != nil {
		for _, d := range mr.Data {
			incomeMap[d.Name] = d.Income
		}
	}

	for i, m := range months {
		income := incomeMap[monthNames[i]]
		expense := monthlyExpenses[m]
		charts = append(charts, ChartData{
			Name:   monthNames[i],
			Income: income,
			Profit: income - expense,
		})
	}

	response.OK(w, charts)
}

func (h *Handler) ProfitLoss(w http.ResponseWriter, r *http.Request) {
	start := r.URL.Query().Get("start")
	end := r.URL.Query().Get("end")
	if start == "" || end == "" {
		response.BadRequest(w, "start and end query params required")
		return
	}

	// Local: expenses
	expense, err := h.repo.ExpenseBetween(start, end)
	if err != nil {
		response.InternalError(w, "Failed to calculate expenses")
		return
	}

	// Remote: income from Transaction Service
	type incomeResp struct {
		Success bool `json:"success"`
		Data    struct {
			Total float64 `json:"total"`
		} `json:"data"`
	}
	var ir incomeResp
	income := 0.0
	if err := httpclient.Get(fmt.Sprintf("%s/api/transactions/income-between?start=%s&end=%s", h.transactionURL, start, end), &ir); err != nil {
		log.Printf("WARN: Failed to get income for profit-loss: %v", err)
	} else {
		income = ir.Data.Total
	}

	response.OK(w, ProfitLossReport{
		Income:  income,
		Expense: expense,
		Profit:  income - expense,
	})
}
