package server_test

import (
	"errors"
	"net/http"
	http_errors "route256/cart/internal/infra/http/errors"
	"testing"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/require"
)

func TestDeleteItemHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		url      string
		mock     func(s *suite)
		wantCode int
		wantErr  string
	}{
		{
			name: "Ok",
			url:  "/user/23/cart/14",
			mock: func(s *suite) {
				s.cartServiceMock.DeleteItemFromCartMock.Expect(
					minimock.AnyContext,
					uint64(23), uint64(14),
				).Return(nil)
			},
			wantCode: http.StatusNoContent,
		},
		{
			name:     "invalid user ID",
			url:      "/user/a/cart/14",
			mock:     func(_ *suite) {},
			wantCode: http.StatusBadRequest,
			wantErr:  http_errors.ErrInvalidUserID,
		},
		{
			name:     "invalid sku ID",
			url:      "/user/2/cart/b",
			mock:     func(_ *suite) {},
			wantCode: http.StatusBadRequest,
			wantErr:  http_errors.ErrInvalidSkuID,
		},
		{
			name:     "not valid user ID",
			url:      "/user/-1/cart/14",
			mock:     func(_ *suite) {},
			wantCode: http.StatusBadRequest,
			wantErr:  http_errors.ErrUserIDMustBeNaturalNumber,
		},
		{
			name:     "not valid sku ID",
			url:      "/user/2/cart/-2",
			mock:     func(_ *suite) {},
			wantCode: http.StatusBadRequest,
			wantErr:  http_errors.ErrSkuIDMustBeNaturalNumber,
		},
		{
			name: "internal error",
			url:  "/user/2/cart/14",
			mock: func(s *suite) {
				s.cartServiceMock.DeleteItemFromCartMock.Expect(
					minimock.AnyContext,
					uint64(2), uint64(14),
				).Return(errors.New("db down"))
			},
			wantCode: http.StatusInternalServerError,
			wantErr:  http_errors.ErrInternalServer,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := newSuite(t)
			tc.mock(s)

			rr := s.DoJSON(s.mux, http.MethodDelete, tc.url, nil)

			if tc.wantErr == "" {
				require.Equal(t, tc.wantCode, rr.Code)
				return
			}
			assertJSONError(t, rr, tc.wantCode, tc.wantErr)
		})
	}
}
