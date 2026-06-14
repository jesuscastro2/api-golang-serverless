package repository

import (
	"api-golang/internal/domain"
	"database/sql"
)

type PostgresUserRepository struct {
	DB *sql.DB
}

func (r *PostgresUserRepository) Create(user *domain.User) error {

	query := `
	INSERT INTO users(name,email,password)
	VALUES($1,$2,$3)
	`

	_, err := r.DB.Exec(
		query,
		user.Name,
		user.Email,
		user.Password,
	)

	return err
}

func (r *PostgresUserRepository) GetAll() ([]domain.User, error) {

	var users []domain.User

	rows, err := r.DB.Query(
		"SELECT id,name,email,password FROM users",
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {

		var user domain.User

		err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.Password,
		)

		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	return users, nil
}

func (r *PostgresUserRepository) GetByID(id int) (*domain.User, error) {

	var user domain.User

	err := r.DB.QueryRow(
		"SELECT id,name,email,password FROM users WHERE id=$1",
		id,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Password,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *PostgresUserRepository) Update(user *domain.User) error {

	_, err := r.DB.Exec(
		"UPDATE users SET name=$1,email=$2 WHERE id=$3",
		user.Name,
		user.Email,
		user.ID,
	)

	return err
}

func (r *PostgresUserRepository) Delete(id int) error {

	_, err := r.DB.Exec(
		"DELETE FROM users WHERE id=$1",
		id,
	)

	return err
}

func (r *PostgresUserRepository) GetByEmail(email string) (*domain.User, error) {

	var user domain.User

	err := r.DB.QueryRow(
		"SELECT id,name,email,password FROM users WHERE email=$1",
		email,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Password,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
