package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"route256/cart/internal/app/server"
	csmock "route256/cart/internal/app/server/minimock"
	"route256/cart/internal/infra/tracing"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

type suite struct {
	t               *testing.T
	mc              *minimock.Controller
	cartServiceMock *csmock.CartServiceMock
	mux             *http.ServeMux
}

func newSuite(t *testing.T) *suite {
	t.Helper()
	mc := minimock.NewController(t)
	cs := csmock.NewCartServiceMock(mc)
	tracer := tracing.NewNoop().Tracer

	s := server.New(cs, tracer)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /user/{"+server.UserID+"}/cart", s.GetCartHandler)
	mux.HandleFunc("POST /user/{"+server.UserID+"}/cart/{"+server.SkuID+"}", s.AddItemToCartHandler)
	mux.HandleFunc("DELETE /user/{"+server.UserID+"}/cart/{"+server.SkuID+"}", s.DeleteItemHandler)
	mux.HandleFunc("DELETE /user/{"+server.UserID+"}/cart", s.ClearCartHandler)
	mux.HandleFunc("POST  /checkout/{"+server.UserID+"}", s.CheckoutHandler)

	return &suite{
		t:               t,
		mc:              mc,
		cartServiceMock: cs,
		mux:             mux,
	}
}

func do(mux http.Handler, method, path string, body []byte, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	return rr
}

func (s *suite) DoJSON(mux http.Handler, method, path string, payload any) *httptest.ResponseRecorder {
	if payload != nil {
		body, err := json.Marshal(payload)
		if err != nil {
			require.NoError(s.t, err, "marshal JSON payload")
		}
		return do(mux, method, path, body, map[string]string{"Content-Type": "application/json"})
	}
	return do(mux, method, path, []byte{}, map[string]string{"Content-Type": "application/json"})
}

func assertJSONError(t *testing.T, rr *httptest.ResponseRecorder, wantCode int, wantMsg string) {
	t.Helper()
	type errResp struct {
		Error string `json:"error"`
	}
	var out errResp
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode json: %v; body=%q", err, rr.Body.String())
	}

	assert.Equal(t, wantCode, rr.Code)
	assert.Equal(t, wantMsg, out.Error)
}
