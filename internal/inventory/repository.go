package inventory

import "database/sql"

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// ── Categories ──────────────────────────────────────

func (r *Repository) ListCategories() ([]Category, error) {
	rows, err := r.db.Query("SELECT id, name FROM categories ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cats []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		cats = append(cats, c)
	}
	return cats, nil
}

func (r *Repository) CreateCategory(name string) (int64, error) {
	var id int64
	err := r.db.QueryRow("INSERT INTO categories (name) VALUES ($1) RETURNING id", name).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

// ── Products ────────────────────────────────────────

func (r *Repository) ListProducts() ([]Product, error) {
	rows, err := r.db.Query(`
		SELECT p.id, p.code, p.name, p.category_id, COALESCE(c.name,''), 
		       p.buy_price, p.sell_price, p.stock, p.min_stock, p.created_at
		FROM products p
		LEFT JOIN categories c ON p.category_id = c.id
		ORDER BY p.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Code, &p.Name, &p.CategoryID, &p.CategoryName,
			&p.BuyPrice, &p.SellPrice, &p.Stock, &p.MinStock, &p.CreatedAt); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func (r *Repository) GetProduct(id int64) (*Product, error) {
	p := &Product{}
	err := r.db.QueryRow(`
		SELECT p.id, p.code, p.name, p.category_id, COALESCE(c.name,''),
		       p.buy_price, p.sell_price, p.stock, p.min_stock, p.created_at
		FROM products p
		LEFT JOIN categories c ON p.category_id = c.id
		WHERE p.id = $1
	`, id).Scan(&p.ID, &p.Code, &p.Name, &p.CategoryID, &p.CategoryName,
		&p.BuyPrice, &p.SellPrice, &p.Stock, &p.MinStock, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *Repository) CreateProduct(req CreateProductRequest) (int64, error) {
	var id int64
	err := r.db.QueryRow(`
		INSERT INTO products (code, name, category_id, buy_price, sell_price, stock, min_stock)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id
	`, req.Code, req.Name, req.CategoryID, req.BuyPrice, req.SellPrice, req.Stock, req.MinStock).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *Repository) UpdateProduct(id int64, req CreateProductRequest) error {
	_, err := r.db.Exec(`
		UPDATE products SET code=$1, name=$2, category_id=$3, buy_price=$4, sell_price=$5, stock=$6, min_stock=$7
		WHERE id=$8
	`, req.Code, req.Name, req.CategoryID, req.BuyPrice, req.SellPrice, req.Stock, req.MinStock, id)
	return err
}

func (r *Repository) DeleteProduct(id int64) error {
	_, err := r.db.Exec("DELETE FROM products WHERE id = $1", id)
	return err
}

func (r *Repository) AdjustStock(id int64, quantity int) error {
	_, err := r.db.Exec("UPDATE products SET stock = stock - $1 WHERE id = $2", quantity, id)
	return err
}

func (r *Repository) LowStockProducts() ([]Product, error) {
	rows, err := r.db.Query(`
		SELECT p.id, p.code, p.name, p.category_id, COALESCE(c.name,''),
		       p.buy_price, p.sell_price, p.stock, p.min_stock, p.created_at
		FROM products p
		LEFT JOIN categories c ON p.category_id = c.id
		WHERE p.stock <= p.min_stock
		ORDER BY p.stock ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Code, &p.Name, &p.CategoryID, &p.CategoryName,
			&p.BuyPrice, &p.SellPrice, &p.Stock, &p.MinStock, &p.CreatedAt); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func (r *Repository) LowStockCount() (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM products WHERE stock <= min_stock").Scan(&count)
	return count, err
}

// ── Services ────────────────────────────────────────

func (r *Repository) ListServices() ([]ServiceItem, error) {
	rows, err := r.db.Query("SELECT id, name, price FROM services ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var svcs []ServiceItem
	for rows.Next() {
		var s ServiceItem
		if err := rows.Scan(&s.ID, &s.Name, &s.Price); err != nil {
			return nil, err
		}
		svcs = append(svcs, s)
	}
	return svcs, nil
}

func (r *Repository) CreateService(req CreateServiceRequest) (int64, error) {
	var id int64
	err := r.db.QueryRow("INSERT INTO services (name, price) VALUES ($1, $2) RETURNING id", req.Name, req.Price).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *Repository) UpdateService(id int64, req CreateServiceRequest) error {
	_, err := r.db.Exec("UPDATE services SET name=$1, price=$2 WHERE id=$3", req.Name, req.Price, id)
	return err
}

func (r *Repository) DeleteService(id int64) error {
	_, err := r.db.Exec("DELETE FROM services WHERE id = $1", id)
	return err
}
