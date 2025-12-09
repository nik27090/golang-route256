package model

type Order struct {
	ID     int64
	UserID int64
	Status OrderStatus
	Items  []Item
}

type Item struct {
	SkuID int64
	Count uint32
}

type OrderStatus string

func (s OrderStatus) String() string {
	return string(s)
}

const (
	OrderStatusNew             OrderStatus = "new"
	OrderStatusAwaitingPayment OrderStatus = "awaiting payment"
	OrderStatusFailed          OrderStatus = "failed"
	OrderStatusPaid            OrderStatus = "paid"
	OrderStatusCancelled       OrderStatus = "cancelled"
)
