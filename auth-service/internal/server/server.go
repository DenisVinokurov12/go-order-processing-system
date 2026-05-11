package server

import (
	"context"

	pb "github.com/DenisVinokurov12/go-order-processing-system/auth-service/internal/pb/auth"
	"github.com/DenisVinokurov12/go-order-processing-system/auth-service/internal/service"
)

type server struct {
	pb.UnimplementedAuthServiceServer
	service *service.AuthService
}

func NewServer(service *service.AuthService) pb.AuthServiceServer {
	return &server{service: service}
}

func (s *server) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	err := s.service.Register(req.GetEmail(), req.GetPassword())

	if err != nil {
		return nil, err
	}

	return &pb.RegisterResponse{}, nil
}
func (s *server) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	token, err := s.service.Login(req.GetEmail(), req.GetPassword())

	if err != nil {
		return nil, err
	}

	return &pb.LoginResponse{Token: token}, nil
}

func (s *server) Validate(ctx context.Context, req *pb.ValidateRequest) (*pb.ValidateResponse, error) {
	userId, err := s.service.Validate(req.GetToken())

	if err != nil {
		return nil, err
	}

	return &pb.ValidateResponse{UserId: userId}, nil
}
