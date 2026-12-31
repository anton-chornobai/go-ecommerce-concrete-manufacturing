package jwtmanager

import (
	"context"
	"errors"
)

type TokenService struct{}

func NewTokenService() *TokenService {
	return &TokenService{}
}

type contextKey string

const claimsKey contextKey = "jwtClaims"

func AddClaimsToContext(ctx context.Context, claims map[string]interface{}) context.Context {
	return context.WithValue(ctx, claimsKey, claims)
}

func GetUsersID(tokenString string) (string, error) {
	claims, err := ValidateToken(tokenString)
	if err != nil {
		return "", err
	}

	sub, ok := claims["sub"].(string)
	if !ok || sub == "" {
		return "", errors.New("subject claim not found in token")
	}

	return sub, nil
}
