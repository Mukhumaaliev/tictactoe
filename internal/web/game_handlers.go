package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"tictactoe/internal/domain"
)

type GameHandler struct {
	service domain.GameService
}

func NewGameHandler(service domain.GameService) *GameHandler {
	return &GameHandler{
		service: service,
	}
}

func (h *GameHandler) Create(w http.ResponseWriter, r *http.Request) {
	game, err := h.service.CreateGame(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	wgame := DomainToWeb(game)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(wgame); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (h *GameHandler) MakeMove(w http.ResponseWriter, r *http.Request) {
	uuidstr := r.PathValue("uuid")
	var game Game
	if err := json.NewDecoder(r.Body).Decode(&game); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	dgame, err := h.service.NextMove(r.Context(), uuidstr, WebToDomain(&game))
	if err != nil {
		if errors.Is(err, ErrWinRobot) || errors.Is(err, ErrPersonWon) || errors.Is(err, ErrDraw) {
			http.Error(w, err.Error(), http.StatusOK)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return

	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(DomainToWeb(dgame)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
