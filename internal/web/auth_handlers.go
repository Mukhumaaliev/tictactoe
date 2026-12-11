package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"tictactoe/internal/domain"
)

type AuthHandler struct {
	authService domain.AuthService
}

func NewAuthHandler(authservice domain.AuthService) AuthHandler {
	return AuthHandler{
		authService: authservice,
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var user domain.SignUpRequest
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Неправильный формат запроса!", http.StatusBadRequest)
	}
	if err := h.authService.Register(r.Context(), user); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Пользователь успешно зарегистрирован!"})
}

func (h *AuthHandler) Authenticate(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorizatin")
	if authHeader == "" {
		http.Error(w, "Not authorizated!", http.StatusUnauthorized)
		return

	}
	parts := strings.Split(authHeader, " ")
	if parts[0] != "Basic" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var user domain.SignUpRequest
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Неправильный формат запроса!", http.StatusBadRequest)
		return
	}
	userId, err := h.authService.Authenticate(r.Context(), user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"UserID": string(userId[:])})
}
