package server

import (
	"net/http"
	"route256/cart/internal/dto"
	"strconv"
)

// DELETE /user/{userId}/cart/{skuId}
func (s *Server) DeleteItemHandler(w http.ResponseWriter, r *http.Request) {
	var request dto.DeleteItemRequest

	userID, err := strconv.ParseInt(r.PathValue(UserID), 10, 64)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid User ID")
		return
	}
	request.UserID = userID

	skuID, err := strconv.ParseInt(r.PathValue(SkuID), 10, 64)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid Sku ID")
		return
	}
	request.SkuID = skuID

	if err := request.Validate(); err != nil {
		WriteError(w, err.Code, err.Message)
		return
	}

	if err := s.cartService.DeleteItemFromCart(r.Context(), uint64(request.UserID), uint64(request.SkuID)); err != nil {
		WriteError(w, http.StatusInternalServerError, "Cannot delete item in cart")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
