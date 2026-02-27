package finance

import "time"

type Expense struct {
	ID          int64     `json:"id"`
	Description string    `json:"description"`
	Amount      float64   `json:"amount"`
	Category    string    `json:"category"`
	CreatedAt   time.Time `json:"created_at"`
}

type CreateExpenseRequest struct {
	Description string  `json:"description"`
	Amount      float64 `json:"amount"`
	Category    string  `json:"category"`
}

type DashboardStats struct {
	IncomeToday       float64 `json:"incomeToday"`
	ExpenseToday      float64 `json:"expenseToday"`
	TransactionsToday int     `json:"transactionsToday"`
	LowStockCount     int     `json:"lowStockCount"`
}

type ProfitLossReport struct {
	Income  float64 `json:"income"`
	Expense float64 `json:"expense"`
	Profit  float64 `json:"profit"`
}

type ChartData struct {
	Name   string  `json:"name"`
	Income float64 `json:"income"`
	Profit float64 `json:"profit"`
}
