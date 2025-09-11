package server_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"route256/cart/internal/domain/model"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServer_CheckoutHandler(t *testing.T) {
	t.Parallel()

	const defaultPath = "/checkout/7"

	t.Run("ok", func(t *testing.T) {
		t.Parallel()

		const (
			orderID = 1
		)
		suit := newSuite(t)
		suit.cartServiceMock.CheckoutMock.Return(orderID, nil)

		resp := doJSON(suit.mux, http.MethodPost, defaultPath, nil)

		require.Equal(t, http.StatusOK, resp.Code)
		var got struct {
			OrderID int64 `json:"order_id"`
		}
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &got))
		assert.EqualValues(t, orderID, got.OrderID)
	})

	t.Run("bad user id: not a number", func(t *testing.T) {
		t.Parallel()

		const (
			path = "/checkout/zxc"
		)
		suit := newSuite(t)

		resp := doJSON(suit.mux, http.MethodPost, path, nil)
		assertJSONError(t, resp, http.StatusBadRequest, "Invalid User ID")
	})

	t.Run("bad user id: negative", func(t *testing.T) {
		t.Parallel()

		const (
			path = "/checkout/-1"
		)
		suit := newSuite(t)

		resp := doJSON(suit.mux, http.MethodPost, path, nil)
		assertJSONError(t, resp, http.StatusBadRequest, "Идентификатор пользователя должен быть натуральным числом (больше нуля)\n")
	})

	t.Run("cart not found", func(t *testing.T) {
		t.Parallel()

		suit := newSuite(t)
		suit.cartServiceMock.CheckoutMock.Return(0, model.ErrCartNotFound)

		resp := doJSON(suit.mux, http.MethodPost, defaultPath, nil)

		assertJSONError(t, resp, http.StatusNotFound, "Cart not found")
	})

	t.Run("Internal error", func(t *testing.T) {
		t.Parallel()

		suit := newSuite(t)
		suit.cartServiceMock.CheckoutMock.Return(0, errors.New("boom"))

		resp := doJSON(suit.mux, http.MethodPost, defaultPath, nil)

		assertJSONError(t, resp, http.StatusInternalServerError, "Internal error")
	})
}
