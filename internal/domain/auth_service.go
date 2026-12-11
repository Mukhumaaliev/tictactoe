package domain

import (
	"context"
	"errors"
	"uuid"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserAlreadyExists  = errors.New("пользователь с таким логином уже существует")
	ErrInvalidCredentials = errors.New("неверный логин или пароль")
	ErrUserNotFound       = errors.New("пользователь не найден")
)

type AuthService struct {
	repo UserRepository
}

type UserRepository interface {
	Save(ctx context.Context, user *User) error
	GetUserByLogin(ctx context.Context, login string) (*User, error)
}

func (s *AuthService) Register(ctx context.Context, req SignUpRequest) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user := NewUser(req.Login, string(hash))
	return s.repo.Save(ctx, user)
}

func (s *AuthService) Authenticate(ctx context.Context, req SignUpRequest) (uuid.UUID, error) {

	user, err := s.repo.GetUserByLogin(ctx, req.Login)
	if err != nil {
		return uuid.UUID{}, ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.HashPassword), []byte(req.Password)); err != nil {
		return uuid.UUID{}, ErrInvalidCredentials
	}
	return user.ID, nil
}
