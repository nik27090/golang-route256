package server

import (
	"errors"
	"net/http"
	"route256/cart/internal/domain/model"
	"route256/cart/internal/dto"
	http_errors "route256/cart/internal/infra/http/errors"
	"route256/cart/internal/infra/logger"
	"strconv"
)

// POST /checkout/<user_id>
func (s *Server) CheckoutHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, err := strconv.ParseInt(r.PathValue(UserID), 10, 64)
	if err != nil {
		logger.InfowCtx(ctx, "Invalid user id", "error", err)
		WriteError(w, http.StatusBadRequest, http_errors.ErrInvalidUserID)
		return
	}
	if userID < 1 {
		logger.InfowCtx(ctx, "Invalid user id", "error", err)
		WriteError(w, http.StatusBadRequest, http_errors.ErrUserIDMustBeNaturalNumber)
		return
	}

	orderID, err := s.cartService.Checkout(r.Context(), userID)

	if err != nil {
		if errors.Is(err, model.ErrCartNotFound) {
			logger.InfowCtx(ctx, "Cart not found", "error", err)
			WriteError(w, http.StatusNotFound, http_errors.ErrCartNotFound)
			return
		}

		logger.ErrorwCtx(ctx, "Internal error", "error", err)
		WriteError(w, http.StatusInternalServerError, http_errors.ErrInternalServer)
		return
	}

	WriteJSON(w, http.StatusOK, dto.CheckoutResponse{OrderID: orderID})
}
