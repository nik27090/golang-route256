package server

import (
	"errors"
	"log/slog"
	"net/http"
	"route256/cart/internal/domain/model"
	"route256/cart/internal/dto"
	http_errors "route256/cart/internal/infra/http/errors"
	"strconv"
)

// POST /checkout/<user_id>
func (s *Server) CheckoutHandler(w http.ResponseWriter, r *http.Request) {
	ctx, span := s.tracer.Start(r.Context(), CheckoutRoute)
	defer span.End()

	userID, err := strconv.ParseInt(r.PathValue(UserID), 10, 64)
	if err != nil {
		slog.Error("checkout error", "error", err)
		WriteError(w, http.StatusBadRequest, http_errors.ErrInvalidUserID)
		return
	}
	if userID < 1 {
		slog.Error("checkout error", "user_id", userID, "error", err)
		WriteError(w, http.StatusBadRequest, http_errors.ErrUserIDMustBeNaturalNumber)
		return
	}

	orderID, err := s.cartService.Checkout(ctx, userID)

	if err != nil {
		if errors.Is(err, model.ErrCartNotFound) {
			slog.Error("checkout error", "user_id", userID, "error", err)
			WriteError(w, http.StatusNotFound, http_errors.ErrCartNotFound)
			return
		}

		slog.Error("checkout error", "user_id", userID, "error", err)
		WriteError(w, http.StatusInternalServerError, http_errors.ErrInternalServer)
		return
	}

	WriteJSON(w, http.StatusOK, dto.CheckoutResponse{OrderID: orderID})
}
