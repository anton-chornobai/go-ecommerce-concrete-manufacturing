package userrepo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/anton-chornobai/beton.git/internal/modules/auth/domain"
)

var ErrUserAlreadyExists = errors.New("user already exists")

type UserRepository struct {
	DB *sql.DB
}

func (r *UserRepository) Signup(user *domain.User) error {
	_, err := r.DB.Exec(
		`INSERT INTO users (id, number, role) VALUES ($1, $2, $3)`,
		user.ID,
		user.Number,
		user.Role,
	)
	return err
}

func (r *UserRepository) SignupByEmail(
	ctx context.Context,
	user *domain.User,
	verificationHash string,
	expiresAt *time.Time,
) error {
	query := `
	INSERT INTO users (id, role, email, password, verification_hash, verification_expires_at)
	VALUES ($1, $2, $3, $4, $5, $6)
	ON CONFLICT (email) DO NOTHING
	RETURNING id;
	`

	var insertedID string
	err := r.DB.QueryRowContext(ctx, query,
		user.ID,
		user.Role,
		user.Email,
		user.Password,
		verificationHash,
		expiresAt,
	).Scan(&insertedID)

	if err != nil {
		if err == sql.ErrNoRows {
			return ErrUserAlreadyExists
		}
		return fmt.Errorf("insert user: %w", err)
	}

	return nil
}

func (r *UserRepository) LoginByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User

	row := r.DB.QueryRowContext(ctx,
		`SELECT id, email, password, role, name, verified, verification_hash, verification_expires_at FROM users WHERE email=$1`,
		email,
	)
	err := row.Scan(
		&user.ID,
		&user.Email,
		&user.Password,
		&user.Role,
		&user.Name,
		&user.IsVerified,
		&user.VerificationHash,
		&user.VerificationExpiresAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no such user with email %s", email)
		}
		return nil, fmt.Errorf("error scanning password: %w", err)
	}

	return &user, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User

	row := r.DB.QueryRowContext(ctx,
		`SELECT id, number, name, surname, role, email, created_at, address, verified, verification_hash, verification_expires_at
		 FROM users
		 WHERE email = $1`,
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
		&user.VerificationHash,
		&user.VerificationExpiresAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) IsAdmin(id string) (bool, error) {
	var isAdmin bool
	err := r.DB.QueryRow(
		`SELECT role = 'admin' FROM users WHERE id = $1`, id,
	).Scan(&isAdmin)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, domain.ErrUserNotFound
		}
		return false, fmt.Errorf("не вдалося перевірити роль користувача: %w", err)
	}

	return isAdmin, nil
}
