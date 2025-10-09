package server

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"route256/cart/internal/domain/model"
	"route256/cart/internal/dto"
	http_errors "route256/cart/internal/infra/http/errors"
	"strconv"
)

// POST /user/{user_id}/cart/{sku_id}
func (s *Server) AddItemToCartHandler(w http.ResponseWriter, r *http.Request) {
	ctx, span := s.tracer.Start(r.Context(), AddItemToCardRoute)
	defer span.End()

	var request dto.AddItemRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		if Write413IfTooLarge(w, err) {
			slog.Error("add items error", "error", err)
			return
		}
		slog.Error("add items error", "error", err)
		WriteError(w, http.StatusBadRequest, http_errors.ErrInvalidJSONBody)
		return
	}
	userID, err := strconv.ParseInt(r.PathValue(UserID), 10, 64)
	if err != nil {
		slog.Error("add items error", "error", err)
		WriteError(w, http.StatusBadRequest, http_errors.ErrInvalidUserID)
		return
	}
	request.UserID = userID

	skuID, err := strconv.ParseInt(r.PathValue(SkuID), 10, 64)
	if err != nil {
		slog.Error("add items error", "user_id", userID, "error", err)
		WriteError(w, http.StatusBadRequest, http_errors.ErrInvalidSkuID)
		return
	}
	request.SkuID = skuID

	if err := request.Validate(); err != nil {
		slog.Error("add items error", "user_id", userID, "sku_id", skuID, "error", err)
		WriteError(w, err.Code, err.Message)
		return
	}

	item := model.Item{
		UserID: uint64(request.UserID),
		SkuID:  uint64(request.SkuID),
		Count:  uint64(request.Count),
	}

	if err := s.cartService.AddItemToCart(ctx, item); err != nil {
		if errors.Is(err, model.ErrProductNotFound) {
			slog.Error("add items error", "user_id", userID, "item", item, "error", err)
			WriteError(w, http.StatusPreconditionFailed, http_errors.ErrSkuMustExistInProductService)
			return
		}
		if errors.Is(err, model.ErrStockOverflow) {
			slog.Error("add items error", "user_id", userID, "item", item, "error", err)
			WriteError(w, http.StatusPreconditionFailed, http_errors.ErrProductGreaterQuantityThanInStock)
			return
		}

		slog.Error("add items error", "user_id", userID, "item", item, "error", err)
		WriteError(w, http.StatusInternalServerError, http_errors.ErrInternalServer)
		return
	}

	w.WriteHeader(http.StatusOK)
}
