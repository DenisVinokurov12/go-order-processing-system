package service

import (
	"context"
)

type User struct {
	ID    string
	Email string
}

type AuthClient interface {
	GetUserById(ctx context.Context, userId string) (*User, error)
}
