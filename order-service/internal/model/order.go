package model

import (
	"fmt"
	"slices"
	"time"

	"github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/errs"
)

type Order struct {
	ID        string
	UserID    string
	Amount    float64
	Status    OrderStatus
	CreatedAt time.Time
}

type OrderStatus int

const (
	ORDER_STATUS_UNSPECIFIED OrderStatus = iota
	ORDER_STATUS_NEW
	ORDER_STATUS_PAID
	ORDER_STATUS_DONE
	ORDER_STATUS_CANCELLED
)

var statusLabels = map[OrderStatus]string{
	ORDER_STATUS_UNSPECIFIED: "Unspecified",
	ORDER_STATUS_NEW:         "New",
	ORDER_STATUS_PAID:        "Paid",
	ORDER_STATUS_DONE:        "Done",
	ORDER_STATUS_CANCELLED:   "Cancelled",
}

var allowedOrderStatusChanges = map[OrderStatus][]OrderStatus{
	ORDER_STATUS_NEW: {
		ORDER_STATUS_PAID,
		ORDER_STATUS_CANCELLED,
	},
	ORDER_STATUS_PAID: {
		ORDER_STATUS_DONE,
		ORDER_STATUS_CANCELLED,
	},
	ORDER_STATUS_DONE:      {},
	ORDER_STATUS_CANCELLED: {},
}

func (s OrderStatus) CanTransitTo(newStatus OrderStatus) error {
	allowedOrderStatuses, ok := allowedOrderStatusChanges[s]

	if !ok {
		return fmt.Errorf("%w: %s", errs.ErrUnexpectedStatus, s)
	}
	if !slices.Contains(allowedOrderStatuses, newStatus) {
		return fmt.Errorf("%s -> %s: %w", s, newStatus, errs.ErrBadStatusTransition)
	}

	return nil
}

func (s OrderStatus) String() string {
	if str, ok := statusLabels[s]; ok {
		return str
	}

	return fmt.Sprintf("OrderStatus(%d)", int(s))
}
