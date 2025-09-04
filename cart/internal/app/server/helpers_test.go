package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"route256/cart/internal/app/server"
	server_test "route256/cart/internal/app/server/minimock"
	"testing"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

type Suite struct {
	T               *testing.T
	MC              *minimock.Controller
	CartServiceMock *server_test.CartServiceMock
	Mux             *http.ServeMux
}

func NewSuite(t *testing.T) *Suite {
	t.Helper()
	mc := minimock.NewController(t)
	cs := server_test.NewCartServiceMock(mc)

	s := server.New(cs)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /user/{"+server.UserID+"}/cart", s.GetCartHandler)
	mux.HandleFunc("POST /user/{"+server.UserID+"}/cart/{"+server.SkuID+"}", s.AddItemToCartHandler)
	mux.HandleFunc("DELETE /user/{"+server.UserID+"}/cart/{"+server.SkuID+"}", s.DeleteItemHandler)
	mux.HandleFunc("DELETE /user/{"+server.UserID+"}/cart", s.ClearCartHandler)

	return &Suite{
		T:               t,
		MC:              mc,
		CartServiceMock: cs,
		Mux:             mux,
	}
}

func Do(mux http.Handler, method, path string, body []byte, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	return rr
}

func DoJSON(mux http.Handler, method, path string, payload any) *httptest.ResponseRecorder {
	if payload != nil {
		body, err := json.Marshal(payload)
		if err != nil {
			panic(err)
		}
		return Do(mux, method, path, body, map[string]string{"Content-Type": "application/json"})
	}
	return Do(mux, method, path, []byte{}, map[string]string{"Content-Type": "application/json"})
}

func AssertJSONError(t *testing.T, rr *httptest.ResponseRecorder, wantCode int, wantMsg string) {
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
