package finance

import "database/sql"

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListExpenses() ([]Expense, error) {
	rows, err := r.db.Query("SELECT id, description, amount, category, created_at FROM expenses ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var expenses []Expense
	for rows.Next() {
		var e Expense
		if err := rows.Scan(&e.ID, &e.Description, &e.Amount, &e.Category, &e.CreatedAt); err != nil {
			return nil, err
		}
		expenses = append(expenses, e)
	}
	return expenses, nil
}

func (r *Repository) CreateExpense(req CreateExpenseRequest) (int64, error) {
	var id int64
	err := r.db.QueryRow(
		"INSERT INTO expenses (description, amount, category) VALUES ($1, $2, $3) RETURNING id",
		req.Description, req.Amount, req.Category,
	).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *Repository) UpdateExpense(id int64, req CreateExpenseRequest) error {
	_, err := r.db.Exec(
		"UPDATE expenses SET description=$1, amount=$2, category=$3 WHERE id=$4",
		req.Description, req.Amount, req.Category, id,
	)
	return err
}

func (r *Repository) DeleteExpense(id int64) error {
	_, err := r.db.Exec("DELETE FROM expenses WHERE id = $1", id)
	return err
}

func (r *Repository) TodayExpenseTotal() (float64, error) {
	var total sql.NullFloat64
	err := r.db.QueryRow("SELECT SUM(amount) FROM expenses WHERE created_at::date = CURRENT_DATE").Scan(&total)
	if err != nil {
		return 0, err
	}
	return total.Float64, nil
}

func (r *Repository) ExpenseBetween(start, end string) (float64, error) {
	var total sql.NullFloat64
	err := r.db.QueryRow(
		"SELECT SUM(amount) FROM expenses WHERE created_at::date BETWEEN $1 AND $2",
		start, end,
	).Scan(&total)
	if err != nil {
		return 0, err
	}
	return total.Float64, nil
}

func (r *Repository) MonthlyExpenses(year string) (map[string]float64, error) {
	rows, err := r.db.Query(`
		SELECT TO_CHAR(created_at, 'MM') as month, SUM(amount) as total
		FROM expenses
		WHERE EXTRACT(YEAR FROM created_at) = $1
		GROUP BY TO_CHAR(created_at, 'MM')
	`, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]float64)
	for rows.Next() {
		var month string
		var total sql.NullFloat64
		if err := rows.Scan(&month, &total); err != nil {
			return nil, err
		}
		result[month] = total.Float64
	}
	return result, nil
}
