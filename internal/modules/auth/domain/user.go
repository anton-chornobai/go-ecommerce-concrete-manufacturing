package domain

import (
	"errors"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	RoleCustomer = "customer"
	RoleAdmin    = "admin"

	minPasswordChars = 15
	maxPasswordBytes = 72
	maxEmailBytes    = 254
	maxNameChars     = 50
	maxAddressChars  = 255
)

var (
	ErrUserNotFound = errors.New("користувача не знайдено")
	ErrUnauthorized = errors.New("недостатньо прав")

	ErrInvalidID        = errors.New("некоректний ідентифікатор")
	ErrInvalidRole      = errors.New("некоректна роль")
	ErrInvalidEmail     = errors.New("некоректна електронна адреса")
	ErrPasswordTooShort = errors.New("пароль має містити щонайменше 15 символів")
	ErrPasswordTooLong  = errors.New("пароль занадто довгий")
	ErrPasswordRequired = errors.New("відсутній хеш пароля")
	ErrInvalidName      = errors.New("некоректне ім'я")
	ErrInvalidSurname   = errors.New("некоректне прізвище")
	ErrInvalidNumber    = errors.New("некоректний номер телефону")
	ErrInvalidAddress   = errors.New("некоректна адреса")
)

var (
	// Letters of any alphabet, joined by a space, apostrophe or hyphen.
	nameRegexp = regexp.MustCompile(`^\p{L}[\p{L}\p{M}]*([ '’ʼ-]\p{L}[\p{L}\p{M}]*)*$`)
	// E.164, for example +380501234567.
	phoneRegexp = regexp.MustCompile(`^\+[1-9]\d{7,14}$`)
)

type User struct {
	ID                    string
	Role                  string
	Address               string
	Name                  string
	Surname               string
	Email                 string
	Password              string
	VerificationHash      string
	IsVerified            bool
	Number                *string
	CreatedAt             time.Time
	VerificationExpiresAt *time.Time
}

type Claims struct {
	Number string `json:"number"`
	Role   string `json:"role"`
	ID     string `json:"id"`
	jwt.RegisteredClaims
}

type NewUserParams struct {
	Email        string
	PasswordHash string
	Name         string
	Surname      string
	Address      string
	Number       *string
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func ValidateEmail(email string) error {
	if len(email) > maxEmailBytes {
		return ErrInvalidEmail
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return ErrInvalidEmail
	}
	host := email[strings.LastIndex(email, "@")+1:]
	if !strings.Contains(host, ".") || strings.HasSuffix(host, ".") {
		return ErrInvalidEmail
	}
	return nil
}

// ValidatePassword checks the raw password. Call it before hashing.
func ValidatePassword(password string) error {
	if utf8.RuneCountInString(password) < minPasswordChars {
		return ErrPasswordTooShort
	}
	if len(password) > maxPasswordBytes {
		return ErrPasswordTooLong
	}
	return nil
}

func validName(s string) bool {
	return utf8.RuneCountInString(s) <= maxNameChars && nameRegexp.MatchString(s)
}

// validateCredentials checks what every user must have.
func (u *User) validateCredentials() error {
	var errs []error
	if _, err := uuid.Parse(u.ID); err != nil {
		errs = append(errs, ErrInvalidID)
	}
	if u.Role != RoleCustomer && u.Role != RoleAdmin {
		errs = append(errs, ErrInvalidRole)
	}
	if err := ValidateEmail(u.Email); err != nil {
		errs = append(errs, err)
	}
	if u.Password == "" {
		errs = append(errs, ErrPasswordRequired)
	}
	return errors.Join(errs...)
}

// Validate checks a full user profile.
func (u *User) Validate() error {
	errs := []error{u.validateCredentials()}
	if !validName(u.Name) {
		errs = append(errs, ErrInvalidName)
	}
	if !validName(u.Surname) {
		errs = append(errs, ErrInvalidSurname)
	}
	if utf8.RuneCountInString(u.Address) > maxAddressChars {
		errs = append(errs, ErrInvalidAddress)
	}
	if u.Number != nil && !phoneRegexp.MatchString(*u.Number) {
		errs = append(errs, ErrInvalidNumber)
	}
	return errors.Join(errs...)
}

func CreateUserWithEmail(email, passwordHash string) (*User, error) {
	u := &User{
		ID:       uuid.NewString(),
		Role:     RoleCustomer,
		Email:    NormalizeEmail(email),
		Password: passwordHash,
	}
	if err := u.validateCredentials(); err != nil {
		return nil, err
	}
	return u, nil
}

func CreateUser(p NewUserParams) (*User, error) {
	u := &User{
		ID:       uuid.NewString(),
		Role:     RoleCustomer,
		Email:    NormalizeEmail(p.Email),
		Password: p.PasswordHash,
		Name:     strings.TrimSpace(p.Name),
		Surname:  strings.TrimSpace(p.Surname),
		Address:  strings.TrimSpace(p.Address),
		Number:   p.Number,
	}
	if err := u.Validate(); err != nil {
		return nil, err
	}
	return u, nil
}
