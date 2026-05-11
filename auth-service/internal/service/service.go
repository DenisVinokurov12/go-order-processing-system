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
	Register(user *model.User) error
	GetUserByEmail(email string) (*model.User, error)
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

func (s *AuthService) Register(email, password string) error {
	existedUser, err := s.repo.GetUserByEmail(email)

	if err != nil {
		return err
	}
	if existedUser != nil {
		return errors.New("user with this email already exists")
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

	return s.repo.Register(user)
}

func (s *AuthService) Login(email, password string) (string, error) {
	existedUser, err := s.repo.GetUserByEmail(email)

	if err != nil {
		return "", err
	}
	if existedUser == nil {
		return "", errors.New("user with this email not found")
	}
	if err = s.hasher.Compare([]byte(password), []byte(existedUser.GetPassword())); err != nil {
		return "", err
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

	if errors.Is(err, errs.ErrUserNotFound) {
		return nil, errs.ErrUserNotFound
	}

	if err != nil {
		return nil, err
	}

	return user, nil
}
