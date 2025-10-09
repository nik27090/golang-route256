package server

import (
	"log/slog"
	"net/http"
	"route256/cart/internal/dto"
	http_errors "route256/cart/internal/infra/http/errors"
	"strconv"
)

// DELETE /user/{userId}/cart/{skuId}
func (s *Server) DeleteItemHandler(w http.ResponseWriter, r *http.Request) {
	ctx, span := s.tracer.Start(r.Context(), DeleteItemRoute)
	defer span.End()

	var request dto.DeleteItemRequest
	userID, err := strconv.ParseInt(r.PathValue(UserID), 10, 64)
	if err != nil {
		slog.Error("delete item error", "error", err)
		WriteError(w, http.StatusBadRequest, http_errors.ErrInvalidUserID)
		return
	}
	request.UserID = userID

	skuID, err := strconv.ParseInt(r.PathValue(SkuID), 10, 64)
	if err != nil {
		slog.Error("delete item error", "user_id", userID, "error", err)
		WriteError(w, http.StatusBadRequest, http_errors.ErrInvalidSkuID)
		return
	}
	request.SkuID = skuID

	if err := request.Validate(); err != nil {
		slog.Error("delete item error", "user_id", userID, "sku_id", skuID, "error", err)
		WriteError(w, err.Code, err.Message)
		return
	}

	if err := s.cartService.DeleteItemFromCart(ctx, uint64(request.UserID), uint64(request.SkuID)); err != nil {
		slog.Error("delete item error", "user_id", userID, "sku_id", skuID, "error", err)
		WriteError(w, http.StatusInternalServerError, http_errors.ErrInternalServer)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
