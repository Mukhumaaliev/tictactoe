package web

import (
	"errors"
	"tictactoe/internal/domain"
)

type Game struct {
	UUID   string            `json:"uuid"`
	Board  domain.Board      `json:"board"`
	Status domain.GameStatus `json:"status"`
}

type User struct {
	Login string `json:"login"`
	Password string `json:"-"`
}

var (
	ErrWinRobot  = errors.New("Игра закончилась! Робот выиграл!")
	ErrPersonWon = errors.New("Игра закончилась! Вы выиграли в этой игре!")
	ErrDraw      = errors.New("Игра закончилась ничьей!")
)
