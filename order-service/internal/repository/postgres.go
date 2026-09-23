package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/errs"
	"github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/model"
)

type PostgresOrderRepo struct {
	db *sql.DB
}

func NewPostgresOrderRepo(db *sql.DB) *PostgresOrderRepo {
	return &PostgresOrderRepo{db: db}
}

func (pr PostgresOrderRepo) Create(ctx context.Context, order *model.Order) (*model.Order, error) {
	query := "INSERT INTO orders (user_id, amount, status) VALUES ($1, $2, $3) RETURNING id, user_id, amount, status, created_at"

	createdOrder := &model.Order{}

	err := pr.db.
		QueryRowContext(ctx, query, order.UserID, order.Amount, int(order.Status)).
		Scan(&createdOrder.ID, &createdOrder.UserID, &createdOrder.Amount, &createdOrder.Status, &createdOrder.CreatedAt)

	if err != nil {
		return nil, err
	}

	return createdOrder, nil
}

func (pr PostgresOrderRepo) GetById(ctx context.Context, orderId string) (*model.Order, error) {
	query := "SELECT id, user_id, amount, status, created_at FROM orders WHERE id = $1"

	order := &model.Order{}

	err := pr.db.
		QueryRowContext(ctx, query, orderId).
		Scan(
			&order.ID,
			&order.UserID,
			&order.Amount,
			&order.Status,
			&order.CreatedAt,
		)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, errs.ErrOrderNotFound
	}

	if err != nil {
		return nil, err
	}

	return order, nil
}

func (pr PostgresOrderRepo) GetByUserId(ctx context.Context, userId string) ([]*model.Order, error) {
	query := `
		SELECT id, user_id, amount, status, created_at
		FROM orders
		WHERE user_id = $1
	`

	rows, err := pr.db.QueryContext(ctx, query, userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*model.Order

	for rows.Next() {
		order := &model.Order{}

		err = rows.Scan(
			&order.ID,
			&order.UserID,
			&order.Amount,
			&order.Status,
			&order.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		orders = append(orders, order)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return orders, nil
}

func (pr PostgresOrderRepo) UpdateStatus(ctx context.Context, orderId string, status model.OrderStatus) (*model.Order, error) {
	query := `
		UPDATE orders
		SET status = $1
		WHERE id = $2
		RETURNING id, user_id, amount, status, created_at
	`

	order := &model.Order{}

	err := pr.db.QueryRowContext(ctx, query, status, orderId).Scan(
		&order.ID,
		&order.UserID,
		&order.Amount,
		&order.Status,
		&order.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return order, nil
}
