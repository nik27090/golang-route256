package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"route256/cart/internal/domain/model"
	"route256/cart/internal/dto"
	http_errors "route256/cart/internal/infra/http/errors"
	"route256/cart/internal/infra/logger"
	"strconv"
)

// POST /user/{user_id}/cart/{sku_id}
func (s *Server) AddItemToCartHandler(w http.ResponseWriter, r *http.Request) {
	var request dto.AddItemRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		if Write413IfTooLarge(w, err) {
			logger.InfowCtx(r.Context(), "Body to large", "error", err)
			return
		}
		logger.InfowCtx(r.Context(), "Invalid json body", "error", err)
		WriteError(w, http.StatusBadRequest, http_errors.ErrInvalidJSONBody)
		return
	}
	userID, err := strconv.ParseInt(r.PathValue(UserID), 10, 64)
	if err != nil {
		logger.InfowCtx(r.Context(), "Invalid user id", "error", err)
		WriteError(w, http.StatusBadRequest, http_errors.ErrInvalidUserID)
		return
	}
	request.UserID = userID

	skuID, err := strconv.ParseInt(r.PathValue(SkuID), 10, 64)
	if err != nil {
		logger.InfowCtx(r.Context(), "Invalid sku id", "error", err)
		WriteError(w, http.StatusBadRequest, http_errors.ErrInvalidSkuID)
		return
	}
	request.SkuID = skuID

	if err := request.Validate(); err != nil {
		logger.InfowCtx(r.Context(), "Invalid request", "error", err)
		WriteError(w, err.Code, err.Message)
		return
	}

	item := model.Item{
		UserID: uint64(request.UserID),
		SkuID:  uint64(request.SkuID),
		Count:  uint64(request.Count),
	}

	if err := s.cartService.AddItemToCart(r.Context(), item); err != nil {
		if errors.Is(err, model.ErrProductNotFound) {
			logger.InfowCtx(r.Context(), "Product not found", "error", err)
			WriteError(w, http.StatusPreconditionFailed, http_errors.ErrSkuMustExistInProductService)
			return
		}
		if errors.Is(err, model.ErrStockOverflow) {
			logger.InfowCtx(r.Context(), "Stock overflow", "error", err)
			WriteError(w, http.StatusPreconditionFailed, http_errors.ErrProductGreaterQuantityThanInStock)
			return
		}

		logger.ErrorwCtx(r.Context(), "Internal error", "user_id", userID, "item", item, "error", err)
		WriteError(w, http.StatusInternalServerError, http_errors.ErrInternalServer)
		return
	}

	w.WriteHeader(http.StatusOK)
}
