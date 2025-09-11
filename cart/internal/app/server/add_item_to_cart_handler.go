package server

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"route256/cart/internal/domain/model"
	"route256/cart/internal/dto"
	"strconv"
)

// POST /user/{user_id}/cart/{sku_id}
func (s *Server) AddItemToCartHandler(w http.ResponseWriter, r *http.Request) {
	var request dto.AddItemRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		if Write413IfTooLarge(w, err) {
			return
		}
		WriteError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}
	userID, err := strconv.ParseInt(r.PathValue(UserID), 10, 64)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid User ID")
		return
	}
	request.UserID = userID

	skuID, err := strconv.ParseInt(r.PathValue(SkuID), 10, 64)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid Sku ID")
		return
	}
	request.SkuID = skuID

	if err := request.Validate(); err != nil {
		WriteError(w, err.Code, err.Message)
		return
	}

	item := model.Item{
		UserID: uint64(request.UserID),
		SkuID:  uint64(request.SkuID),
		Count:  uint64(request.Count),
	}

	if err := s.cartService.AddItemToCart(r.Context(), item); err != nil {
		if errors.Is(err, model.ErrProductNotFound) {
			WriteError(w, http.StatusPreconditionFailed, "SKU должен существовать в сервисе product-service")
			return
		}
		if errors.Is(err, model.ErrStockOverflow) {
			WriteError(w, http.StatusPreconditionFailed, "Невозможно добавить товара по количеству больше, чем есть в стоках")
			return
		}

		slog.Error("add items by user id", "user_id", userID, "item", item, "error", err)
		WriteError(w, http.StatusInternalServerError, "Cannot add item to cart")
		return
	}

	w.WriteHeader(http.StatusOK)
}
