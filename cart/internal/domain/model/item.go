package model

type Item struct {
	UserID uint64 `json:"user_id"`
	SkuID  uint64 `json:"sku_id"`
	Count  uint64 `json:"count"`
}
