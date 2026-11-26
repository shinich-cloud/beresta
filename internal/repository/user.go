package repository

import (
	"database/sql"

	"beresta/internal/model"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user model.User) error {
	_, err := r.db.Exec(
		"INSERT INTO users (username, email, password) VALUES ($1, $2, $3)",
		user.Username, user.Email, user.Password,
	)
	return err
}

func (r *UserRepository) GetByEmail(email string) (model.User, error) {
	row := r.db.QueryRow(
		"SELECT id, username, email, password FROM users WHERE email = $1",
		email,
	)

	var user model.User
	err := row.Scan(&user.ID, &user.Username, &user.Email, &user.Password)
	return user, err
}
