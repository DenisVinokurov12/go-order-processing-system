package service

import (
	"context"
	"errors"

	"github.com/DenisVinokurov12/go-order-processing-system/auth-service/internal/errs"
	"github.com/DenisVinokurov12/go-order-processing-system/auth-service/internal/model"
	"github.com/DenisVinokurov12/go-order-processing-system/auth-service/internal/security"
	"github.com/google/uuid"
)

type UserRepository interface {
	Register(ctx context.Context, user *model.User) error
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	GetUserById(ctx context.Context, id string) (*model.User, error)
}

type AuthService struct {
	repo         UserRepository
	hasher       security.Hasher
	tokenManager security.TokenManager
}

func NewAuthService(repo UserRepository, hasher security.Hasher, manager security.TokenManager) *AuthService {
	return &AuthService{repo: repo, hasher: hasher, tokenManager: manager}
}

func (s *AuthService) Register(ctx context.Context, email, password string) error {
	_, err := s.repo.GetUserByEmail(ctx, email)

	if err == nil {
		return errs.ErrUserAlreadyExists
	}

	if !errors.Is(err, errs.ErrUserNotFound) {
		return err
	}

	if ctx.Err() != nil {
		return ctx.Err()
	}

	passwordHash, err := s.hasher.Hash(password)

	if err != nil {
		return err
	}

	user := &model.User{
		Id:       uuid.New().String(),
		Email:    email,
		Password: string(passwordHash),
	}

	return s.repo.Register(ctx, user)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	existedUser, err := s.repo.GetUserByEmail(ctx, email)

	if errors.Is(err, errs.ErrUserNotFound) {
		return "", errs.ErrInvalidCredentials
	}
	if err != nil {
		return "", err
	}

	if ctx.Err() != nil {
		return "", ctx.Err()
	}

	err = s.hasher.Compare([]byte(password), []byte(existedUser.GetPassword()))

	if err != nil {
		return "", errs.ErrInvalidCredentials
	}

	token, err := s.tokenManager.GenerateToken(existedUser.GetID())

	if err != nil {
		return "", err
	}

	return token, nil
}

func (s *AuthService) Validate(token string) (string, error) {
	userId, err := s.tokenManager.ParseToken(token)

	if err != nil {
		return "", err
	}

	return userId, nil
}

func (s *AuthService) GetUserById(ctx context.Context, userId string) (*model.User, error) {
	user, err := s.repo.GetUserById(ctx, userId)

	if err != nil {
		return nil, err
	}

	return user, nil
}
