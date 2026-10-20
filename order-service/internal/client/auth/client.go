package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/errs"
	pb "github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/pb/auth"
	"github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthClient struct {
	client  pb.AuthServiceClient
	timeout time.Duration
}

func NewAuthClient(conn *grpc.ClientConn, timeout time.Duration) *AuthClient {
	return &AuthClient{
		client:  pb.NewAuthServiceClient(conn),
		timeout: timeout,
	}
}

func (ac *AuthClient) GetUserById(ctx context.Context, userId string) (*service.User, error) {
	authCtx, cancel := context.WithTimeout(ctx, ac.timeout)
	defer cancel()

	resp, err := ac.client.GetUserById(authCtx, &pb.GetUserRequest{UserId: userId})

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

	return &service.User{
		ID:    resp.GetUserId(),
		Email: resp.GetEmail(),
	}, nil
}
