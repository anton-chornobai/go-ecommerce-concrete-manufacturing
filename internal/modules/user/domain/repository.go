package domain

import "context"

type Repository interface {
	GetByPhone(number string) (*User, error)
	GetByID(id string) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
}
