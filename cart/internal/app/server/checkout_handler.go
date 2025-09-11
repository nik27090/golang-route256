package server

import (
	"errors"
	"net/http"
	"route256/cart/internal/domain/model"
	"strconv"
)

// POST /checkout/<user_id>
func (s *Server) CheckoutHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseInt(r.PathValue(UserID), 10, 64)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid User ID")
		return
	}
	if userID < 1 {
		WriteError(w, http.StatusBadRequest, "Идентификатор пользователя должен быть натуральным числом (больше нуля)\n")
		return
	}

	orderID, err := s.cartService.Checkout(r.Context(), userID)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrCartNotFound):
			WriteError(w, http.StatusNotFound, "Cart not found")
		default:
			WriteError(w, http.StatusInternalServerError, "Internal error")
		}
		return
	}

	WriteJSON(w, http.StatusOK, map[string]int64{"order_id": orderID})
}
