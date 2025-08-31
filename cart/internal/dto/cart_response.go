package dto

type CartResponse struct {
	Items      []CartItems `json:"items"`
	TotalPrice uint64      `json:"total_price"`
}

type CartItems struct {
	Sku   int64  `json:"sku"`
	Name  string `json:"name"`
	Count uint32 `json:"count"`
	Price uint32 `json:"price"`
}
