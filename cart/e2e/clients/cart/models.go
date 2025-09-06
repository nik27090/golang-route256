//go:build e2e

package e2e_client_cart

type addItemRequest struct {
	Count int64 `json:"count"`
}
