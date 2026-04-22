package service

import (
	"errors"

	"github.com/DenisVinokurov12/go-order-processing-system/auth-service/internal/model"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
	Register(user *model.User) error
	Login(email, password string) (string, error)
	Validate(token string) (string, error)

	GetUserByEmail(email string) (*model.User, error)
}

type AuthService struct {
	repo UserRepository
}

func NewAuthService(repo UserRepository) *AuthService {
	return &AuthService{repo: repo}
}

func (s *AuthService) Register(email, password string) error {
	existedUser, err := s.repo.GetUserByEmail(email)
	if err != nil {
		return err
	}
	if existedUser != nil {
		return errors.New("user with this email already exists")
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(password), bcrypt.DefaultCost)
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
	//TODO implement me
	panic("implement me")
}

func (s *AuthService) Validate(token string) (string, error) {
	//TODO implement me
	panic("implement me")
}
