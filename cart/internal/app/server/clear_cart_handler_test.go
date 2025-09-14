package server_test

import (
	"errors"
	"net/http"
	http_errors "route256/cart/internal/infra/http/errors"
	"testing"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/require"
)

func TestClearCartHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		url       string
		mock      func(s *suite)
		wantCode  int
		wantError string
	}{
		{
			name: "OK",
			url:  "/user/42/cart",
			mock: func(s *suite) {
				s.cartServiceMock.ClearCartByUserIDMock.Expect(
					minimock.AnyContext,
					uint64(42),
				).Return(nil)
			},
			wantCode: http.StatusNoContent,
		},
		{
			name:      "bad user id: not a number",
			url:       "/user/abc/cart",
			mock:      func(*suite) {},
			wantCode:  http.StatusBadRequest,
			wantError: http_errors.ErrInvalidUserID,
		},
		{
			name:      "bad user id: negative",
			url:       "/user/-1/cart",
			mock:      func(*suite) {},
			wantCode:  http.StatusBadRequest,
			wantError: http_errors.ErrUserIDMustBeNaturalNumber,
		},
		{
			name: "internal error",
			url:  "/user/13/cart",
			mock: func(s *suite) {
				s.cartServiceMock.ClearCartByUserIDMock.Expect(
					minimock.AnyContext,
					uint64(13),
				).Return(errors.New("boom"))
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

			rr := s.DoJSON(s.mux, http.MethodDelete, tc.url, nil)

			if tc.wantError == "" {
				require.Equal(t, tc.wantCode, rr.Code)
				return
			}
			assertJSONError(t, rr, tc.wantCode, tc.wantError)
		})
	}
}
