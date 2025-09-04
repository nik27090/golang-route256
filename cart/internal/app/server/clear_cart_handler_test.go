package server_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/require"
)

func TestClearCartHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		url       string
		mock      func(s *Suite)
		wantCode  int
		wantError string
	}{
		{
			name: "OK",
			url:  "/user/42/cart",
			mock: func(s *Suite) {
				s.CartServiceMock.ClearCartByUserIDMock.Expect(
					minimock.AnyContext,
					uint64(42),
				).Return(nil)
			},
			wantCode: http.StatusNoContent,
		},
		{
			name:      "bad user id: not a number",
			url:       "/user/abc/cart",
			mock:      func(*Suite) {},
			wantCode:  http.StatusBadRequest,
			wantError: "Invalid User ID",
		},
		{
			name:      "bad user id: negative",
			url:       "/user/-1/cart",
			mock:      func(*Suite) {},
			wantCode:  http.StatusBadRequest,
			wantError: "Идентификатор пользователя должен быть натуральным числом (больше нуля)\n",
		},
		{
			name: "internal error",
			url:  "/user/13/cart",
			mock: func(s *Suite) {
				s.CartServiceMock.ClearCartByUserIDMock.Expect(
					minimock.AnyContext,
					uint64(13),
				).Return(errors.New("boom"))
			},
			wantCode:  http.StatusInternalServerError,
			wantError: "Cannot clear cart",
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := NewSuite(t)
			tc.mock(s)

			rr := DoJSON(s.Mux, http.MethodDelete, tc.url, nil)

			if tc.wantError == "" {
				require.Equal(t, tc.wantCode, rr.Code)
				return
			}
			AssertJSONError(t, rr, tc.wantCode, tc.wantError)
		})
	}
}
