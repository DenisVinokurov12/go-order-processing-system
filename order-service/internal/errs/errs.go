package errs

import "errors"

var ErrOrderNotFound = errors.New("order not found")
var ErrInvalidStatusCode = errors.New("invalid status code")
var ErrFailedToGetOrder = errors.New("internal error: failed to get order")
var ErrFailedUpdateOrderStatus = errors.New("internal error: failed to update order status")
var ErrUnexpectedStatus = errors.New("unexpected status")
var ErrBadStatusTransition = errors.New("bad status transition")
var ErrUserNotFound = errors.New("user not found")
var ErrAuthServiceIsUnavailable = errors.New("auth service is unavailable")
var ErrRequestCancelled = errors.New("request cancelled")
var ErrInvalidAmount = errors.New("invalid amount")
