package domain

import "time"

type User struct {
	ID         string
	Name       string
	Surname    string
	Email      string
	Role       string
	Address    string
	Number     *string
	CreatedAt  time.Time
	IsVerified bool
}
