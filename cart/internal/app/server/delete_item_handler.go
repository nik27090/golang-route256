package server

import (
	"net/http"
	"route256/cart/internal/dto"
	http_errors "route256/cart/internal/infra/http/errors"
	"route256/cart/internal/infra/logger"
	"strconv"
)

// DELETE /user/{userId}/cart/{skuId}
func (s *Server) DeleteItemHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var request dto.DeleteItemRequest
	userID, err := strconv.ParseInt(r.PathValue(UserID), 10, 64)
	if err != nil {
		logger.InfowCtx(ctx, "Invalid user id", "error", err)
		WriteError(w, http.StatusBadRequest, http_errors.ErrInvalidUserID)
		return
	}
	request.UserID = userID

	skuID, err := strconv.ParseInt(r.PathValue(SkuID), 10, 64)
	if err != nil {
		logger.InfowCtx(ctx, "Invalid sku id", "error", err)
		WriteError(w, http.StatusBadRequest, http_errors.ErrInvalidSkuID)
		return
	}
	request.SkuID = skuID

	if err := request.Validate(); err != nil {
		logger.InfowCtx(ctx, "Invalid request", "error", err)
		WriteError(w, err.Code, err.Message)
		return
	}

	if err := s.cartService.DeleteItemFromCart(r.Context(), uint64(request.UserID), uint64(request.SkuID)); err != nil {
		logger.ErrorwCtx(ctx, "Internal error", "error", err)
		WriteError(w, http.StatusInternalServerError, http_errors.ErrInternalServer)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
