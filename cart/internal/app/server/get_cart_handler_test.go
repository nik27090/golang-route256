package server_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	csMock "route256/cart/internal/app/server/minimock"
	"route256/cart/internal/domain/model"
	"route256/cart/internal/dto"
	http_errors "route256/cart/internal/infra/http/errors"
	"testing"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetCartHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		path  string
		mock  func(cs *csMock.CartServiceMock)
		check func(t *testing.T, rr *httptest.ResponseRecorder)
	}{
		{
			name: "bad user_id: not a number",
			path: "/user/abc/cart",
			mock: func(_ *csMock.CartServiceMock) {},
			check: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assertJSONError(t, rr, http.StatusBadRequest, http_errors.ErrInvalidUserID)
			},
		},
		{
			name: "bad user_id: < 1",
			path: "/user/0/cart",
			mock: func(_ *csMock.CartServiceMock) {},
			check: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assertJSONError(
					t, rr, http.StatusBadRequest,
					http_errors.ErrUserIDMustBeNaturalNumber,
				)
			},
		},
		{
			name: "cart not found -> 404",
			path: "/user/42/cart",
			mock: func(cs *csMock.CartServiceMock) {
				cs.GetCartMock.Expect(minimock.AnyContext, uint64(42)).Return(nil, model.ErrCartNotFound)
			},
			check: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assertJSONError(t, rr, http.StatusNotFound, http_errors.ErrCartNotFound)
			},
		},
		{
			name: "service error -> 500",
			path: "/user/42/cart",
			mock: func(cs *csMock.CartServiceMock) {
				cs.GetCartMock.Expect(minimock.AnyContext, uint64(42)).Return(nil, errors.New("boom"))
			},
			check: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assertJSONError(t, rr, http.StatusInternalServerError, http_errors.ErrInternalServer)
			},
		},
		{
			name: "ok -> 200 with body",
			path: "/user/7/cart",
			mock: func(cs *csMock.CartServiceMock) {
				cs.GetCartMock.Expect(minimock.AnyContext, uint64(7)).Return(&dto.CartResponse{
					Items: []dto.CartItem{
						{Sku: 1, Name: "A", Count: 2, Price: 10},
						{Sku: 2, Name: "B", Count: 1, Price: 20},
					},
					TotalPrice: 40,
				}, nil)
			},
			check: func(t *testing.T, rr *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusOK, rr.Code)

				var got dto.CartResponse
				require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &got))

				assert.Len(t, got.Items, 2)
				assert.EqualValues(t, 40, got.TotalPrice)

				assert.EqualValues(t, int64(1), got.Items[0].Sku)
				assert.Equal(t, "A", got.Items[0].Name)
				assert.EqualValues(t, 2, got.Items[0].Count)
				assert.EqualValues(t, 10, got.Items[0].Price)

				assert.EqualValues(t, int64(2), got.Items[1].Sku)
				assert.Equal(t, "B", got.Items[1].Name)
				assert.EqualValues(t, 1, got.Items[1].Count)
				assert.EqualValues(t, 20, got.Items[1].Price)
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			suite := newSuite(t)
			tt.mock(suite.cartServiceMock)

			rr := suite.DoJSON(suite.mux, http.MethodGet, tt.path, nil)
			tt.check(t, rr)
		})
	}
}
