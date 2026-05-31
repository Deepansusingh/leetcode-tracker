package auth

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	DB *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{DB: db}
}

type User struct {
	ID           string
	Name         string
	Email        string
	PasswordHash string
}

func (r *Repository) CreateUser(
	ctx context.Context,
	name string,
	email string,
	passwordHash string,
) error {

	query := `
	INSERT INTO users (name, email, password_hash)
	VALUES ($1, $2, $3)
	`

	_, err := r.DB.Exec(
		ctx,
		query,
		name,
		email,
		passwordHash,
	)

	return err
}

func (r *Repository) GetUserByEmail(
	ctx context.Context,
	email string,
) (*User, error) {

	query := `
	SELECT id, name, email, password_hash
	FROM users
	WHERE email = $1
	`

	var user User

	err := r.DB.QueryRow(
		ctx,
		query,
		email,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *Repository) GetUserByID(
	ctx context.Context,
	id string,
) (*User, error) {

	query := `
	SELECT id, name, email, password_hash
	FROM users
	WHERE id = $1
	`

	var user User

	err := r.DB.QueryRow(
		ctx,
		query,
		id,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}