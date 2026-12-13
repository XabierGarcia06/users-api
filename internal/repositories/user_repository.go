package repositories

import (
	"errors"

	"database/sql"
	"usersApi/internal/models"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetAll() ([]models.User, error) {
	users := []models.User{}
	rows, err := r.db.Query("SELECT id, name, surname, email, created_at FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var u models.User
		err = rows.Scan(&u.ID, &u.Name, &u.Surname, &u.Email, &u.CreatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (r *UserRepository) GetByID(id int) (*models.User, error) {
	var u models.User

	err := r.db.QueryRow(
		"SELECT id, name, surname, email, created_at FROM users WHERE id = ?", id,
	).Scan(&u.ID, &u.Name, &u.Surname, &u.Email, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.ErrUserNotFound
		}
		return nil, err
	}

	return &u, nil
}