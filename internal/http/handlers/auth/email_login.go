package auth

import (
	"context"
	"encoding/json"
	"errors"

	"net/http"
	"time"

	"github.com/anton-chornobai/beton.git/internal/modules/auth/application"
)

type LoginEmailRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password"`
}

func (s *AuthHandler) LoginByEmail(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), time.Second*5)
	defer cancel()

	var req LoginEmailRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid payload credentials", http.StatusBadRequest)
		return
	}

	token, err := s.UserService.LoginByEmail(ctx, req.Email, req.Password)

	if err != nil {
		if errors.Is(err, application.ErrAccountNotVerified) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden) // 403
			json.NewEncoder(w).Encode(map[string]string{
				"error": "account not verified",
			})
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "jwt",
		Value:    token,
		HttpOnly: true,
		Secure:   false, // set to true on production!!!
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
	})

	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(map[string]any{
		"token": token,
	}); err != nil {
		http.Error(w, "failed to encode response: "+err.Error(), http.StatusInternalServerError)
		return
	}
}
