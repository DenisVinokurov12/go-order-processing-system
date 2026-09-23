package errs

import "errors"

var ErrOrderNotFound = errors.New("order not found")
var ErrInvalidStatusCode = errors.New("invalid status code")
var ErrFailedToGetOrder = errors.New("internal error: failed to get order")
var ErrFailedUpdateOrderStatus = errors.New("internal error: failed to update order status")
var ErrUnexpectedStatus = errors.New("unexpected status")
var ErrBadStatusTransition = errors.New("bad status transition")
