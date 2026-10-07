package server

import (
	"context"
	"errors"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/errs"
	"github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/mapper"
	pb "github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/pb/order"
	"github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/service"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type OrderServer struct {
	pb.UnimplementedOrderServiceServer
	service *service.OrderService
}

func NewOrderServer(service *service.OrderService) pb.OrderServiceServer {
	return &OrderServer{service: service}
}

func (server *OrderServer) Create(ctx context.Context, req *pb.CreateRequest) (*pb.CreateResponse, error) {
	reqCtx, cancel := NewOrderServiceRequestTimeoutContext(ctx)
	defer cancel()

	userId := req.GetUserId()
	amount := req.GetAmount()

	if err := uuid.Validate(userId); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user id")
	}

	order, err := server.service.CreateOrder(reqCtx, userId, amount)

	if err != nil {
		log.Println(err.Error())

		return nil, handleError(err)
	}

	return &pb.CreateResponse{
		Order: mapper.ToProtoOrder(order),
	}, nil
}

func (server *OrderServer) GetByUserId(ctx context.Context, req *pb.GetByUserIdRequest) (*pb.GetByUserIdResponse, error) {
	reqCtx, cancel := NewOrderServiceRequestTimeoutContext(ctx)
	defer cancel()

	userId := req.GetUserId()

	if err := uuid.Validate(userId); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user id")
	}

	orders, err := server.service.GetOrders(reqCtx, userId)

	if err != nil {
		log.Println(err.Error())

		return nil, handleError(err)
	}

	return &pb.GetByUserIdResponse{
		Orders: mapper.ToProtoOrders(orders),
	}, nil
}

func (server *OrderServer) UpdateStatus(ctx context.Context, req *pb.UpdateStatusRequest) (*pb.UpdateStatusResponse, error) {
	orderId := req.GetOrderId()
	orderStatus := req.GetStatus()

	if err := uuid.Validate(orderId); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid order id")
	}

	domainStatus, err := mapper.ProtoToDomainOrderStatus(orderStatus)

	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	order, err := server.service.UpdateStatus(ctx, orderId, domainStatus)

	if errors.Is(err, errs.ErrOrderNotFound) {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	if errors.Is(err, errs.ErrBadStatusTransition) {
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}

	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pb.UpdateStatusResponse{
		Order: mapper.ToProtoOrder(order),
	}, nil
}

func NewOrderServiceRequestTimeoutContext(ctx context.Context) (context.Context, context.CancelFunc) {
	envTimeout, err := strconv.ParseInt(os.Getenv("ORDER_SERVICE_REQUEST_TIMEOUT"), 10, 16)

	if err != nil {
		envTimeout = 5
	}

	return context.WithTimeout(ctx, time.Duration(envTimeout)*time.Second)
}

func handleError(err error) error {
	if errors.Is(err, errs.ErrAuthServiceIsUnavailable) {
		return status.Error(codes.Unavailable, errs.ErrAuthServiceIsUnavailable.Error())
	}
	if errors.Is(err, errs.ErrRequestCancelled) {
		return status.Error(codes.Canceled, errs.ErrRequestCancelled.Error())
	}
	if errors.Is(err, errs.ErrUserNotFound) || errors.Is(err, errs.ErrOrderNotFound) {
		return status.Error(codes.NotFound, "not found")
	}
	if errors.Is(err, errs.ErrInvalidAmount) {
		return status.Error(codes.InvalidArgument, errs.ErrInvalidAmount.Error())
	}
	if errors.Is(err, context.Canceled) {
		return status.Error(codes.Canceled, "cancelled")
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return status.Error(codes.DeadlineExceeded, "deadline exceeded")
	}

	return status.Error(codes.Internal, "internal error")

}
