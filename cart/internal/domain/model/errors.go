package model

import "errors"

var (
	ErrProductNotFound = errors.New("product not found")
	ErrCartNotFound    = errors.New("cart not found")
	ErrCountOverflow   = errors.New("count overflow")
)

type HTTPError struct {
	Code    int
	Message string
}
