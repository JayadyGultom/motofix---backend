package transaction

import "database/sql"

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(t *Transaction, items []TransactionItem) (int64, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var transID int64
	err = tx.QueryRow(`
		INSERT INTO transactions (invoice_no, customer_id, customer_name, mechanic_id, mechanic_name, 
		                          total_amount, discount, payment_method, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id
	`, t.InvoiceNo, t.CustomerID, t.CustomerName, t.MechanicID, t.MechanicName,
		t.TotalAmount, t.Discount, t.PaymentMethod, t.Status).Scan(&transID)
	if err != nil {
		return 0, err
	}

	for _, item := range items {
		_, err := tx.Exec(`
			INSERT INTO transaction_items (transaction_id, item_type, item_id, item_name, quantity, price, subtotal)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`, transID, item.ItemType, item.ItemID, item.ItemName, item.Quantity, item.Price, item.Subtotal)
		if err != nil {
			return 0, err
		}
	}

	return transID, tx.Commit()
}

func (r *Repository) List() ([]Transaction, error) {
	rows, err := r.db.Query(`
		SELECT id, invoice_no, customer_id, customer_name, mechanic_id, mechanic_name,
		       total_amount, discount, payment_method, status, created_at
		FROM transactions ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trans []Transaction
	for rows.Next() {
		var t Transaction
		if err := rows.Scan(&t.ID, &t.InvoiceNo, &t.CustomerID, &t.CustomerName,
			&t.MechanicID, &t.MechanicName, &t.TotalAmount, &t.Discount,
			&t.PaymentMethod, &t.Status, &t.CreatedAt); err != nil {
			return nil, err
		}
		trans = append(trans, t)
	}
	return trans, nil
}

func (r *Repository) GetByID(id int64) (*TransactionDetail, error) {
	t := &TransactionDetail{}
	err := r.db.QueryRow(`
		SELECT id, invoice_no, customer_id, customer_name, mechanic_id, mechanic_name,
		       total_amount, discount, payment_method, status, created_at
		FROM transactions WHERE id = $1
	`, id).Scan(&t.ID, &t.InvoiceNo, &t.CustomerID, &t.CustomerName,
		&t.MechanicID, &t.MechanicName, &t.TotalAmount, &t.Discount,
		&t.PaymentMethod, &t.Status, &t.CreatedAt)
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(`
		SELECT id, transaction_id, item_type, item_id, item_name, quantity, price, subtotal
		FROM transaction_items WHERE transaction_id = $1
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item TransactionItem
		if err := rows.Scan(&item.ID, &item.TransactionID, &item.ItemType, &item.ItemID,
			&item.ItemName, &item.Quantity, &item.Price, &item.Subtotal); err != nil {
			return nil, err
		}
		t.Items = append(t.Items, item)
	}
	return t, nil
}

func (r *Repository) TodayCount() (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM transactions WHERE created_at::date = CURRENT_DATE").Scan(&count)
	return count, err
}

func (r *Repository) TodayIncome() (float64, error) {
	var total sql.NullFloat64
	err := r.db.QueryRow("SELECT SUM(total_amount) FROM transactions WHERE created_at::date = CURRENT_DATE").Scan(&total)
	if err != nil {
		return 0, err
	}
	return total.Float64, nil
}

func (r *Repository) MonthlyIncome(year int) ([]MonthlyData, error) {
	rows, err := r.db.Query(`
		SELECT TO_CHAR(created_at, 'MM') as month, SUM(total_amount) as total
		FROM transactions 
		WHERE EXTRACT(YEAR FROM created_at) = $1
		GROUP BY TO_CHAR(created_at, 'MM')
		ORDER BY month
	`, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	dataMap := make(map[string]float64)
	for rows.Next() {
		var month string
		var total sql.NullFloat64
		if err := rows.Scan(&month, &total); err != nil {
			return nil, err
		}
		dataMap[month] = total.Float64
	}

	months := []string{"01", "02", "03", "04", "05", "06", "07", "08", "09", "10", "11", "12"}
	monthNames := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	var result []MonthlyData
	for i, m := range months {
		result = append(result, MonthlyData{
			Month:  monthNames[i],
			Income: dataMap[m],
		})
	}
	return result, nil
}

func (r *Repository) IncomeBetween(start, end string) (float64, error) {
	var total sql.NullFloat64
	err := r.db.QueryRow(
		"SELECT SUM(total_amount) FROM transactions WHERE created_at::date BETWEEN $1 AND $2",
		start, end,
	).Scan(&total)
	if err != nil {
		return 0, err
	}
	return total.Float64, nil
}

type MonthlyData struct {
	Month  string  `json:"name"`
	Income float64 `json:"income"`
}
