//go:build e2e

package e2e_loms_client

import "strconv"

type Item struct {
	Sku   int64  `json:"sku"`
	Count uint32 `json:"count"`
}

type ItemResp struct {
	Sku   string `json:"sku"`
	Count uint32 `json:"count"`
}

func (item *ItemResp) ToModel() (Item, error) {
	convertedSku, err := strconv.ParseInt(item.Sku, 10, 64)
	if err != nil {
		return Item{}, err
	}
	return Item{
		Sku:   convertedSku,
		Count: item.Count,
	}, nil
}

type OrderCancelReq struct {
	OrderID int64 `json:"orderId"`
}

type OrderCreate struct {
	UserID int64  `json:"userId"`
	Items  []Item `json:"items"`
}

type OrderCreateResp struct {
	UserID  int64  `json:"userId"`
	OrderID string `json:"OrderID"`
}

type OrderInfo struct {
	Status string `json:"status"`
	UserID int64  `json:"userId"`
	Items  []Item `json:"items"`
}

type OrderInfoResp struct {
	Status string     `json:"status"`
	UserID string     `json:"userId"`
	Items  []ItemResp `json:"items"`
}

func (order *OrderInfoResp) ToModel() (OrderInfo, error) {
	convertedUserID, err := strconv.ParseInt(order.UserID, 10, 64)
	if err != nil {
		return OrderInfo{}, err
	}
	convertedItems := make([]Item, len(order.Items))
	for i, item := range order.Items {
		convertedItem, err := item.ToModel()
		if err != nil {
			return OrderInfo{}, err
		}
		convertedItems[i] = convertedItem
	}
	return OrderInfo{
		Status: order.Status,
		UserID: convertedUserID,
		Items:  convertedItems,
	}, nil
}

type OrderPayReq struct {
	OrderID int64 `json:"orderId"`
}

type StocksInfoResp struct {
	Count uint32 `json:"count"`
}
