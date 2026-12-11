package domain

import (
	"context"
	"errors"
)

type Service struct {
	repo GameRepository
}

func NewService(repo GameRepository) GameService {
	return &Service{
		repo: repo,
	}
}

type GameService interface {
	CreateGame(ctx context.Context) (*Game, error)
	GetGame(ctx context.Context, uuid string) (*Game, error)
	NextMove(ctx context.Context, uuid string, newGame *Game) (*Game, error)
}

type GameRepository interface {
	Save(ctx context.Context, game *Game) error
	Get(ctx context.Context, uuid string) (*Game, error)
}

func (s *Service) CreateGame(ctx context.Context) (*Game, error) {
	game := NewGame()
	if err := s.repo.Save(ctx, game); err != nil {
		return nil, err
	}
	return game, nil
}

func (s *Service) GetGame(ctx context.Context, uuid string) (*Game, error) {
	game, err := s.repo.Get(ctx, uuid)
	if err != nil {
		return nil, err
	}
	return game, nil
}

func (s *Service) NextMove(ctx context.Context, uuid string, newGame *Game) (*Game, error) {
	game, err := s.repo.Get(ctx, uuid)

	if err != nil {
		return nil, err
	}
	if game.Status != GameStatusInProgress {
		return nil, errors.New("Игра уже завершена!!")
	}
	if err := isValidBoard(game.Board, newGame.Board); err != nil {
		return nil, err
	}
	game.Board = newGame.Board
	updateGameStatus(game)
	s.repo.Save(ctx, game)
	if game.Status == GameStatusPlayerWon {
		return game, errors.New("Игра закончилась! Вы выиграли в этой игре!")
	}
	if game.Status == GameStatusDraw {
		return game, errors.New("Игра закончилась ничьей!")
	}
	makeRobotMove(game)
	s.repo.Save(ctx, game)
	if game.Status == GameStatusRobotWon {
		return game, errors.New("Игра закончилась! Робот выиграл!")
	}
	return game, nil
}
