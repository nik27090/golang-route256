package server

import (
	"errors"
	"net/http"
	"route256/cart/internal/domain/model"
	"strconv"
)

// GET /user/{user_id}/cart
func (s *Server) GetCartHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseInt(r.PathValue(UserID), 10, 64)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid User ID")
		return
	}
	if userID < 1 {
		WriteError(w, http.StatusBadRequest, "Идентификатор пользователя должен быть натуральным числом (больше нуля)\n")
		return
	}

	cartResponse, err := s.cartService.GetCart(r.Context(), uint64(userID))
	if errors.Is(err, model.ErrCartNotFound) {
		WriteError(w, http.StatusNotFound, "Cart not found")
		return
	}

	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Cannot add item to cart")
		return
	}

	WriteJSON(w, http.StatusOK, cartResponse)
}
