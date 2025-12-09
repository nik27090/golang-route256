package model

type Stock struct {
	SkuID         int64  `json:"sku"`
	TotalCount    uint32 `json:"total_count"`
	ReservedCount uint32 `json:"reserved"`
}
