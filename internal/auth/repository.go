package auth

import (
	"database/sql"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindByUsername(username string) (*User, error) {
	user := &User{}
	err := r.db.QueryRow(
		"SELECT id, username, password, role, name, created_at FROM users WHERE username = $1",
		username,
	).Scan(&user.ID, &user.Username, &user.Password, &user.Role, &user.Name, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *Repository) FindByID(id int64) (*User, error) {
	user := &User{}
	err := r.db.QueryRow(
		"SELECT id, username, password, role, name, created_at FROM users WHERE id = $1",
		id,
	).Scan(&user.ID, &user.Username, &user.Password, &user.Role, &user.Name, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *Repository) FindAll() ([]User, error) {
	rows, err := r.db.Query("SELECT id, username, role, name, created_at FROM users ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Role, &u.Name, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (r *Repository) Create(user *User) (int64, error) {
	var id int64
	err := r.db.QueryRow(
		"INSERT INTO users (username, password, role, name) VALUES ($1, $2, $3, $4) RETURNING id",
		user.Username, user.Password, user.Role, user.Name,
	).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}
