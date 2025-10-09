package server

import (
	"log/slog"
	"net/http"
	http_errors "route256/cart/internal/infra/http/errors"
	"strconv"
)

// DELETE /user/{userId}/cart
func (s *Server) ClearCartHandler(w http.ResponseWriter, r *http.Request) {
	ctx, span := s.tracer.Start(r.Context(), ClearCartRoute)
	defer span.End()

	userID, err := strconv.ParseInt(r.PathValue(UserID), 10, 64)
	if err != nil {
		slog.Error("clear cart error", "user_id", userID, "error", err)
		WriteError(w, http.StatusBadRequest, http_errors.ErrInvalidUserID)
		return
	}
	if userID < 1 {
		slog.Error("clear cart error", "user_id", userID, "error", err)
		WriteError(w, http.StatusBadRequest, http_errors.ErrUserIDMustBeNaturalNumber)
		return
	}

	if err := s.cartService.ClearCartByUserID(ctx, uint64(userID)); err != nil {
		slog.Error("clear cart error", "user_id", userID, "error", err)
		WriteError(w, http.StatusInternalServerError, http_errors.ErrInternalServer)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
