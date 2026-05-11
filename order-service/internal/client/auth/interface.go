package auth

import "context"

type UserDTO struct {
	ID    string
	Email string
}

type Client interface {
	GetUserById(ctx context.Context, userId string) (*UserDTO, error)
}
