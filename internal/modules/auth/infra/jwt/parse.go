package jwtmanager

import (
	"errors"
	"fmt"
	"os"
	jwt "github.com/golang-jwt/jwt/v5"
)


func ParseToken(tokenString string) (jwt.MapClaims, error) {
	secret := os.Getenv("SECRET")
	if secret == "" {
		return nil, errors.New("no secret key found")
	}

	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}