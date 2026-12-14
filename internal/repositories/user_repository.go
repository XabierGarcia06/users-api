package repositories

import (
	"errors"

	"database/sql"
	"usersApi/internal/models"
	"github.com/go-sql-driver/mysql"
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

func (r *UserRepository) Create(input models.CreateUserInput) (*models.User, error) {
	result, err := r.db.Exec("INSERT INTO users (name, surname, email) VALUES (?, ?, ?)", input.Name, input.Surname, input.Email)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return nil, models.ErrEmailAlreadyExists
		}
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil { 
		return nil, err 
	}

	return r.GetByID(int(id))
}

func (r *UserRepository) Delete(id int) error {
	result, err := r.db.Exec("DELETE FROM users WHERE id = ?", id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return models.ErrUserNotFound
	}
	return nil
}

func (r *UserRepository) Update(id int, input models.CreateUserInput) (*models.User, error) {
	_, err := r.db.Exec("UPDATE users SET name = ?, surname = ?, email = ? WHERE id = ?", input.Name, input.Surname, input.Email, id)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return nil, models.ErrEmailAlreadyExists
		}
		return nil, err
	}
	return r.GetByID(id)
}