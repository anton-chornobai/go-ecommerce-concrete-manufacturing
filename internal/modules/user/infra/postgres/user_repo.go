package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/anton-chornobai/beton.git/internal/modules/user/domain"
)

type UserRepository struct {
	DB *sql.DB
}

func (r *UserRepository) GetByPhone(number string) (*domain.User, error) {
	var user domain.User
	row := r.DB.QueryRow(
		`SELECT id, number, name, surname, role, email, created_at, address FROM users WHERE number=$1`,
		number,
	)
	err := row.Scan(
		&user.ID,
		&user.Number,
		&user.Name,
		&user.Surname,
		&user.Role,
		&user.Email,
		&user.CreatedAt,
		&user.Address,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetByID(id string) (*domain.User, error) {
	var user domain.User
	row := r.DB.QueryRow(
		`SELECT id, number, name, surname, role, email, created_at, address, verified FROM users WHERE id=$1`,
		id,
	)
	err := row.Scan(
		&user.ID,
		&user.Number,
		&user.Name,
		&user.Surname,
		&user.Role,
		&user.Email,
		&user.CreatedAt,
		&user.Address,
		&user.IsVerified,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	row := r.DB.QueryRowContext(ctx,
		`SELECT id, number, name, surname, role, email, created_at, address, verified FROM users WHERE email=$1`,
		email,
	)
	err := row.Scan(
		&user.ID,
		&user.Number,
		&user.Name,
		&user.Surname,
		&user.Role,
		&user.Email,
		&user.CreatedAt,
		&user.Address,
		&user.IsVerified,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}
	return &user, nil
}
