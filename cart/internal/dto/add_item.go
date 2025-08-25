package dto

import (
	"errors"
	"net/http"
	"route256/cart/internal/domain/model"

	"github.com/go-playground/validator/v10"
)

const (
	userID = "UserID"
	skuID  = "SkuID"
)

type AddItemRequest struct {
	UserID int64  `json:"user_id" validate:"gt=0"`  // > 0
	SkuID  int64  `json:"sku_id"  validate:"gt=0"`  // > 0
	Count  uint32 `json:"count"    validate:"gt=0"` // > 0
}

func (r AddItemRequest) Validate() *model.HTTPError {
	var validate = validator.New()
	err := validate.Struct(r)
	if err == nil {
		return nil
	}

	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		for _, fe := range ve {
			switch fe.Field() {
			case userID:
				return &model.HTTPError{
					Code:    http.StatusBadRequest,
					Message: "Идентификатор пользователя должен быть натуральным числом (больше нуля)",
				}
			case skuID:
				return &model.HTTPError{
					Code:    http.StatusBadRequest,
					Message: "SKU должен быть натуральным числом (больше нуля)",
				}
			case "Count":
				return &model.HTTPError{
					Code:    http.StatusBadRequest,
					Message: "Количество должно быть натуральным числом (больше нуля)",
				}
			}
		}
	}

	return &model.HTTPError{Code: http.StatusBadRequest, Message: "Некорректный запрос"}
}
