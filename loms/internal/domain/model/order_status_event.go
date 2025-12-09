package model

import "time"

type OrderStatusEvent struct {
	OrderID int64     `json:"order_id"`
	Status  string    `json:"status"`
	Moment  time.Time `json:"moment"`
}
