package service

import (
	"context"
	"errors"
	"fmt"
	"log"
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
		return nil, fmt.Errorf("invalid amount")
	}

	rpcCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	_, err := s.authClient.GetUserById(rpcCtx, userId)

	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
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
	_, err := s.authClient.GetUserById(ctx, userId)

	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	orders, err := s.repo.GetByUserId(ctx, userId)

	if err != nil {
		return nil, fmt.Errorf("failed to get orders: %w", err)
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
