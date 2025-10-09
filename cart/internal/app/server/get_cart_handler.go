package server

import (
	"errors"
	"log/slog"
	"net/http"
	"route256/cart/internal/domain/model"
	http_errors "route256/cart/internal/infra/http/errors"
	"strconv"
)

// GET /user/{user_id}/cart
func (s *Server) GetCartHandler(w http.ResponseWriter, r *http.Request) {
	ctx, span := s.tracer.Start(r.Context(), GetCartRoute)
	defer span.End()

	userID, err := strconv.ParseInt(r.PathValue(UserID), 10, 64)
	if err != nil {
		slog.Error("get cart item error", "error", err)
		WriteError(w, http.StatusBadRequest, http_errors.ErrInvalidUserID)
		return
	}
	if userID < 1 {
		slog.Error("get cart item error", "user_id", userID, "error", err)
		WriteError(w, http.StatusBadRequest, http_errors.ErrUserIDMustBeNaturalNumber)
		return
	}

	cartResponse, err := s.cartService.GetCart(ctx, uint64(userID))
	if errors.Is(err, model.ErrCartNotFound) {
		slog.Error("get cart item error", "user_id", userID, "error", err)
		WriteError(w, http.StatusNotFound, http_errors.ErrCartNotFound)
		return
	}

	if err != nil {
		slog.Error("get cart item error", "user_id", userID, "error", err)
		WriteError(w, http.StatusInternalServerError, http_errors.ErrInternalServer)
		return
	}

	WriteJSON(w, http.StatusOK, cartResponse)
}
