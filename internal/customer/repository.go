package customer

import "database/sql"

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// ── Customers ───────────────────────────────────────

func (r *Repository) ListCustomers() ([]Customer, error) {
	rows, err := r.db.Query("SELECT id, name, phone, address, last_service, created_at FROM customers ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var customers []Customer
	for rows.Next() {
		var c Customer
		if err := rows.Scan(&c.ID, &c.Name, &c.Phone, &c.Address, &c.LastService, &c.CreatedAt); err != nil {
			return nil, err
		}
		customers = append(customers, c)
	}
	return customers, nil
}

func (r *Repository) GetCustomer(id int64) (*Customer, error) {
	c := &Customer{}
	err := r.db.QueryRow(
		"SELECT id, name, phone, address, last_service, created_at FROM customers WHERE id = $1", id,
	).Scan(&c.ID, &c.Name, &c.Phone, &c.Address, &c.LastService, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *Repository) CreateCustomer(req CreateCustomerRequest) (int64, error) {
	var id int64
	err := r.db.QueryRow(
		"INSERT INTO customers (name, phone, address) VALUES ($1, $2, $3) RETURNING id",
		req.Name, req.Phone, req.Address,
	).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *Repository) UpdateCustomer(id int64, req CreateCustomerRequest) error {
	_, err := r.db.Exec(
		"UPDATE customers SET name=$1, phone=$2, address=$3 WHERE id=$4",
		req.Name, req.Phone, req.Address, id,
	)
	return err
}

func (r *Repository) DeleteCustomer(id int64) error {
	_, err := r.db.Exec("DELETE FROM customers WHERE id = $1", id)
	return err
}

func (r *Repository) UpdateLastService(id int64) error {
	_, err := r.db.Exec("UPDATE customers SET last_service = CURRENT_TIMESTAMP WHERE id = $1", id)
	return err
}

// ── Mechanics ───────────────────────────────────────

func (r *Repository) ListMechanics() ([]Mechanic, error) {
	rows, err := r.db.Query(`
		SELECT id, name, phone, role, specialty, commission_rate, rating, total_jobs, status, created_at 
		FROM mechanics ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mechanics []Mechanic
	for rows.Next() {
		var m Mechanic
		if err := rows.Scan(&m.ID, &m.Name, &m.Phone, &m.Role, &m.Specialty,
			&m.CommissionRate, &m.Rating, &m.TotalJobs, &m.Status, &m.CreatedAt); err != nil {
			return nil, err
		}
		mechanics = append(mechanics, m)
	}
	return mechanics, nil
}

func (r *Repository) GetMechanic(id int64) (*Mechanic, error) {
	m := &Mechanic{}
	err := r.db.QueryRow(`
		SELECT id, name, phone, role, specialty, commission_rate, rating, total_jobs, status, created_at 
		FROM mechanics WHERE id = $1
	`, id).Scan(&m.ID, &m.Name, &m.Phone, &m.Role, &m.Specialty,
		&m.CommissionRate, &m.Rating, &m.TotalJobs, &m.Status, &m.CreatedAt)
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (r *Repository) CreateMechanic(req CreateMechanicRequest) (int64, error) {
	var id int64
	err := r.db.QueryRow(`
		INSERT INTO mechanics (name, phone, role, specialty, commission_rate) 
		VALUES ($1, $2, $3, $4, $5) RETURNING id
	`, req.Name, req.Phone, req.Role, req.Specialty, req.CommissionRate).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *Repository) UpdateMechanic(id int64, req CreateMechanicRequest) error {
	_, err := r.db.Exec(`
		UPDATE mechanics SET name=$1, phone=$2, role=$3, specialty=$4, commission_rate=$5 WHERE id=$6
	`, req.Name, req.Phone, req.Role, req.Specialty, req.CommissionRate, id)
	return err
}

func (r *Repository) DeleteMechanic(id int64) error {
	_, err := r.db.Exec("DELETE FROM mechanics WHERE id = $1", id)
	return err
}

func (r *Repository) IncrementJobs(id int64) error {
	_, err := r.db.Exec("UPDATE mechanics SET total_jobs = total_jobs + 1 WHERE id = $1", id)
	return err
}
