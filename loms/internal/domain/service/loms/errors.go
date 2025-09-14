package loms_service

import "errors"

var (
	ErrOrderIsNotAwaitingPayment = errors.New("order is not awaiting payment")
)
