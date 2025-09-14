package server_test

import (
	"errors"
	"net/http"
	"route256/cart/internal/domain/model"
	http_errors "route256/cart/internal/infra/http/errors"
	"testing"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/require"
)

func TestAddItemToCartHandler(t *testing.T) {
	t.Parallel()

	type payload struct {
		Count uint32 `json:"count"`
	}

	tests := []struct {
		name      string
		url       string
		body      any
		mock      func(s *suite)
		wantCode  int
		wantError string
	}{
		{
			name: "OK",
			url:  "/user/42/cart/100500",
			body: payload{Count: 2},
			mock: func(s *suite) {
				s.cartServiceMock.AddItemToCartMock.Expect(
					minimock.AnyContext,
					model.Item{UserID: 42, SkuID: 100500, Count: 2},
				).Return(nil)
			},
			wantCode: http.StatusOK,
		},
		{
			name:      "bad user id",
			url:       "/user/abc/cart/100500",
			body:      payload{Count: 2},
			mock:      func(*suite) {},
			wantCode:  http.StatusBadRequest,
			wantError: http_errors.ErrInvalidUserID,
		},
		{
			name:      "bad sku id",
			url:       "/user/42/cart/xyz",
			body:      payload{Count: 2},
			mock:      func(*suite) {},
			wantCode:  http.StatusBadRequest,
			wantError: http_errors.ErrInvalidSkuID,
		},
		{
			name:      "validation: zero count",
			url:       "/user/42/cart/100500",
			body:      payload{Count: 0},
			mock:      func(*suite) {},
			wantCode:  http.StatusBadRequest,
			wantError: http_errors.ErrCountMustBeNaturalNumber,
		},
		{
			name: "product not found -> 412",
			url:  "/user/42/cart/777",
			body: payload{Count: 1},
			mock: func(s *suite) {
				s.cartServiceMock.AddItemToCartMock.Expect(
					minimock.AnyContext,
					model.Item{UserID: 42, SkuID: 777, Count: 1},
				).Return(model.ErrProductNotFound)
			},
			wantCode:  http.StatusPreconditionFailed,
			wantError: http_errors.ErrSkuMustExistInProductService,
		},
		{
			name: "internal error",
			url:  "/user/42/cart/888",
			body: payload{Count: 3},
			mock: func(s *suite) {
				s.cartServiceMock.AddItemToCartMock.Expect(
					minimock.AnyContext,
					model.Item{UserID: 42, SkuID: 888, Count: 3},
				).Return(errors.New("db down"))
			},
			wantCode:  http.StatusInternalServerError,
			wantError: http_errors.ErrInternalServer,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := newSuite(t)
			tc.mock(s)

			rr := s.DoJSON(s.mux, http.MethodPost, tc.url, tc.body)

			if tc.wantError == "" {
				require.Equal(t, tc.wantCode, rr.Code)
				return
			}
			assertJSONError(t, rr, tc.wantCode, tc.wantError)
		})
	}
}
