package server

import (
	"net/http"
	http_errors "route256/cart/internal/infra/http/errors"
	"route256/cart/internal/infra/logger"
	"strconv"
)

// DELETE /user/{userId}/cart
func (s *Server) ClearCartHandler(w http.ResponseWriter, r *http.Request) {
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

	if err := s.cartService.ClearCartByUserID(r.Context(), uint64(userID)); err != nil {
		logger.ErrorwCtx(ctx, "Internal error", "error", err)
		WriteError(w, http.StatusInternalServerError, http_errors.ErrInternalServer)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
