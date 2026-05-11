package auth

import (
	"context"

	pb "github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/pb/auth"
	"google.golang.org/grpc"
)

type AuthClient struct {
	client pb.AuthServiceClient
}

func NewAuthClient(conn *grpc.ClientConn) Client {
	return &AuthClient{
		client: pb.NewAuthServiceClient(conn),
	}
}

func (ac *AuthClient) GetUserById(ctx context.Context, userId string) (*UserDTO, error) {
	resp, err := ac.client.GetUserById(ctx, &pb.GetUserRequest{UserId: userId})

	if err != nil {
		return nil, err
	}

	return &UserDTO{
		ID:    resp.GetUserId(),
		Email: resp.GetEmail(),
	}, nil
}
