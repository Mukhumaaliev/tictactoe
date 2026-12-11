package datasource

import (
	"context"
	"tictactoe/internal/domain"
)

type userRepository struct {
	Database *Database
}

func NewUserRepository(db *Database) domain.UserRepository {
	return &userRepository{
		Database: db,
	}
}

func (r *userRepository) Save(ctx context.Context, user *domain.User) error {
	if _, err := r.Database.pool.Exec(ctx, "INSERT INTO users (uuid, login, hash_password) VALUES($1, $2, $3)", user.ID, user.Login, user.HashPassword); err != nil {
		return err
	}
	return nil
}

func (r *userRepository) GetUserByLogin(ctx context.Context, login string) (*domain.User, error) {
	row := r.Database.pool.QueryRow(ctx, "SELECT uuid FROM users WHERE login=$1", login)
	var user *domain.User
	if err := row.Scan(&user); err != nil {
		return nil, err
	}
	return user, nil
}
