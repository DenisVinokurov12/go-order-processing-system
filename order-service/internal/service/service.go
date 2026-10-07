package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/client/auth"
	"github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/errs"
	"github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/model"
)

type OrderRepository interface {
	Create(ctx context.Context, order *model.Order) (*model.Order, error)
	GetById(ctx context.Context, orderId string) (*model.Order, error)
	GetByUserId(ctx context.Context, userId string) ([]*model.Order, error)
	UpdateStatus(ctx context.Context, orderId string, status model.OrderStatus) (*model.Order, error)
}

type OrderService struct {
	repo       OrderRepository
	authClient auth.Client
}

func NewOrderService(repo OrderRepository, authClient auth.Client) *OrderService {
	return &OrderService{repo: repo, authClient: authClient}
}

func (s *OrderService) CreateOrder(ctx context.Context, userId string, amount float64) (*model.Order, error) {
	if amount <= 0 {
		return nil, errs.ErrInvalidAmount
	}

	rpcCtx, cancel := newAuthServiceTimeOutContext(ctx)
	defer cancel()

	_, err := s.authClient.GetUserById(rpcCtx, userId)

	if err != nil {
		return nil, err
	}

	orderRequest := &model.Order{
		UserID: userId,
		Amount: amount,
		Status: model.ORDER_STATUS_NEW,
	}

	order, err := s.repo.Create(ctx, orderRequest)

	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	return order, nil
}

func (s *OrderService) GetOrders(ctx context.Context, userId string) ([]*model.Order, error) {
	rpcCtx, cancel := newAuthServiceTimeOutContext(ctx)
	defer cancel()

	_, err := s.authClient.GetUserById(rpcCtx, userId)

	if err != nil {
		return nil, err
	}

	orders, err := s.repo.GetByUserId(ctx, userId)

	if err != nil {
		return nil, err
	}

	return orders, nil
}

func (s *OrderService) UpdateStatus(ctx context.Context, orderId string, status model.OrderStatus) (*model.Order, error) {
	currentOrder, err := s.repo.GetById(ctx, orderId)

	if errors.Is(err, errs.ErrOrderNotFound) {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	if err != nil {
		log.Println(err)
		return nil, errs.ErrFailedToGetOrder
	}

	err = currentOrder.Status.CanTransitTo(status)

	if err != nil {
		return nil, err
	}

	order, err := s.repo.UpdateStatus(ctx, orderId, status)

	if err != nil {
		log.Println(err)
		return nil, errs.ErrFailedUpdateOrderStatus
	}

	return order, nil
}

func newAuthServiceTimeOutContext(ctx context.Context) (context.Context, context.CancelFunc) {
	envTimeout, err := strconv.ParseInt(os.Getenv("AUTH_SERVICE_GRPC_TIMEOUT"), 10, 16)

	if err != nil {
		envTimeout = 3
	}

	return context.WithTimeout(ctx, time.Duration(envTimeout)*time.Second)
}
