package server

import (
	"context"
	"errors"

	"github.com/DenisVinokurov12/go-order-processing-system/auth-service/internal/errs"
	pb "github.com/DenisVinokurov12/go-order-processing-system/auth-service/internal/pb/auth"
	"github.com/DenisVinokurov12/go-order-processing-system/auth-service/internal/service"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthServer struct {
	pb.UnimplementedAuthServiceServer
	service *service.AuthService
}

func NewServer(service *service.AuthService) *AuthServer {
	return &AuthServer{service: service}
}

func (s *AuthServer) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	err := s.service.Register(ctx, req.GetEmail(), req.GetPassword())

	if err != nil {
		return nil, err
	}

	return &pb.RegisterResponse{}, nil
}

func (s *AuthServer) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	token, err := s.service.Login(ctx, req.GetEmail(), req.GetPassword())

	if err != nil {
		return nil, err
	}

	return &pb.LoginResponse{Token: token}, nil
}

func (s *AuthServer) Validate(ctx context.Context, req *pb.ValidateRequest) (*pb.ValidateResponse, error) {
	userId, err := s.service.Validate(req.GetToken())

	if err != nil {
		return nil, err
	}

	return &pb.ValidateResponse{UserId: userId}, nil
}

func (s *AuthServer) GetUserById(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	userId := req.GetUserId()

	if err := uuid.Validate(userId); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user ID format")
	}

	user, err := s.service.GetUserById(ctx, userId)

	if errors.Is(err, errs.ErrUserNotFound) {
		return nil, status.Errorf(codes.NotFound, "user not found")
	}

	if err != nil {
		return nil, status.Errorf(codes.Internal, "internal error: %v", err)
	}

	return &pb.GetUserResponse{
		UserId: user.Id,
		Email:  user.Email,
	}, nil
}
