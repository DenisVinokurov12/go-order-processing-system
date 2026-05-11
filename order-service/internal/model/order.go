package model

import (
	"time"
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

func (s OrderStatus) IsValid() bool {
	return s >= ORDER_STATUS_UNSPECIFIED && s <= ORDER_STATUS_CANCELLED
}
