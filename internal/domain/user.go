package domain

import "uuid"

type User struct {
	ID           uuid.UUID `json:"uuid"`
	Login        string    `json:"login"`
	HashPassword string    `json:"hash_password"`
}

type SignUpRequest struct {
	Login    string
	Password string
}

func NewUser(login, hash string) *User {
	return &User{
		ID:           uuid.New(),
		Login:        login,
		HashPassword: hash,
	}
}
