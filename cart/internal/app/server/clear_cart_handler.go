package server

import (
	"net/http"
	"strconv"
)

// DELETE /user/{userId}/cart
func (s *Server) ClearCartHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseInt(r.PathValue(UserID), 10, 64)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid User ID")
		return
	}
	if userID < 1 {
		WriteError(w, http.StatusBadRequest, "Идентификатор пользователя должен быть натуральным числом (больше нуля)\n")
		return
	}

	if err := s.cartService.ClearCartByUserID(r.Context(), uint64(userID)); err != nil {
		WriteError(w, http.StatusInternalServerError, "Cannot clear cart")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
