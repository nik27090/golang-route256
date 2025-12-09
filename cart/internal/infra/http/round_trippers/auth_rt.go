package round_trippers

import "net/http"

type AuthTransport struct {
	Token string
	Base  http.RoundTripper
}

func (t *AuthTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	req := r.Clone(r.Context())
	if t.Token != "" {
		req.Header.Set("X-API-KEY", t.Token)
	}
	return t.Base.RoundTrip(req)
}
