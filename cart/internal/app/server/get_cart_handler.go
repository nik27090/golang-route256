package server

import (
	"errors"
	"net/http"
	"route256/cart/internal/domain/model"
	http_errors "route256/cart/internal/infra/http/errors"
	"route256/cart/internal/infra/logger"
	"strconv"
)

// GET /user/{user_id}/cart
func (s *Server) GetCartHandler(w http.ResponseWriter, r *http.Request) {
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

	cartResponse, err := s.cartService.GetCart(r.Context(), uint64(userID))
	if errors.Is(err, model.ErrCartNotFound) {
		logger.InfowCtx(ctx, "Cart not found", "error", err)
		WriteError(w, http.StatusNotFound, http_errors.ErrCartNotFound)
		return
	}

	if err != nil {
		logger.ErrorwCtx(ctx, "Internal error", "error", err)
		WriteError(w, http.StatusInternalServerError, http_errors.ErrInternalServer)
		return
	}

	WriteJSON(w, http.StatusOK, cartResponse)
}
