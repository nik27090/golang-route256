package repository

import "errors"

var (
	ErrNotFound              = errors.New("not found")
	ErrDuplicate             = errors.New("already exists")
	ErrNotCorrectState       = errors.New("not in the correct state")
	ErrStockLimitIsNotEnough = errors.New("not enough stocks")
)
