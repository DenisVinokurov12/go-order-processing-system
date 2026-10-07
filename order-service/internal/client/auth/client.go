package auth

import (
	"context"
	"fmt"

	"github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/errs"
	pb "github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/pb/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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
		st, ok := status.FromError(err)

		if ok {
			switch st.Code() {
			case codes.NotFound:
				return nil, errs.ErrUserNotFound
			case codes.DeadlineExceeded, codes.Unavailable:
				return nil, fmt.Errorf("%w: %w", errs.ErrAuthServiceIsUnavailable, err)
			case codes.Canceled:
				return nil, errs.ErrRequestCancelled
			default:
				return nil, fmt.Errorf("internal error: %w", err)
			}
		}

		return nil, fmt.Errorf("internal error: %w", err)
	}

	return &UserDTO{
		ID:    resp.GetUserId(),
		Email: resp.GetEmail(),
	}, nil
}
