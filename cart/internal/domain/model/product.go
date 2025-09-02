package model

type Product struct {
	Name  string `json:"name"`
	Price uint32 `json:"price"`
	Sku   uint64 `json:"sku"`
}
