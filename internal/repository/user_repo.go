package repository

import (
	"backend-dev/internal/models"
	"database/sql"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) CreateUser(user *models.User) error {
	//database logic to create user
	query := `INSERT INTO users (name, dob) VALUES ($1, $2) RETURNING id`
	err := r.db.QueryRow(query, user.Name, user.Dob).Scan(&user.ID)
	if err != nil {
		return err
	}
	return nil
}


func (r *UserRepository) GetUser(id string) (*models.User, error) {
	//database logic to get user by id
	user := &models.User{}
	query := `SELECT id, name, dob FROM users WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&user.ID, &user.Name, &user.Dob)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepository) UpdateUser(id string, user *models.User) (error) {
	//database logic to update user
	query := `UPDATE users SET name = $1, dob = $2 WHERE id = $3`
	result, err := r.db.Exec(query, user.Name, user.Dob, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *UserRepository) DeleteUser(id string) error {
	//database logic to delete user
	query := `DELETE FROM users WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *UserRepository) ListUsers() ([]models.User, error) {
	//database logic to list all users
	query := `SELECT id, name, dob FROM users`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Name, &user.Dob)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

