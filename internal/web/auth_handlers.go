package web

import (
	"encoding/json"
	"net/http"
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
		return
	}
	if err := h.authService.Register(r.Context(), user); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Пользователь успешно зарегистрирован!"})
}

func (h *AuthHandler) Authenticate(w http.ResponseWriter, r *http.Request) {
	username, password, ok := r.BasicAuth()
	if !ok {
		http.Error(w, "Пользователь не авторизоване", http.StatusUnauthorized)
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
