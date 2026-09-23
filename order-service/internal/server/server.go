package server

import (
	"context"
	"errors"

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

func (os *OrderServer) Create(ctx context.Context, req *pb.CreateRequest) (*pb.CreateResponse, error) {
	userId := req.GetUserId()
	amount := req.GetAmount()

	if err := uuid.Validate(userId); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user id")
	}

	order, err := os.service.CreateOrder(ctx, userId, amount)

	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pb.CreateResponse{
		Order: mapper.ToProtoOrder(order),
	}, nil
}

func (os *OrderServer) GetByUserId(ctx context.Context, req *pb.GetByUserIdRequest) (*pb.GetByUserIdResponse, error) {
	userId := req.GetUserId()

	if err := uuid.Validate(userId); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user id")
	}

	orders, err := os.service.GetOrders(ctx, userId)

	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pb.GetByUserIdResponse{
		Orders: mapper.ToProtoOrders(orders),
	}, nil
}

func (os *OrderServer) UpdateStatus(ctx context.Context, req *pb.UpdateStatusRequest) (*pb.UpdateStatusResponse, error) {
	orderId := req.GetOrderId()
	orderStatus := req.GetStatus()

	if err := uuid.Validate(orderId); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid order id")
	}

	domainStatus, err := mapper.ProtoToDomainOrderStatus(orderStatus)

	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	order, err := os.service.UpdateStatus(ctx, orderId, domainStatus)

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
