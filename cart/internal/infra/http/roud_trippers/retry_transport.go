package roud_trippers

import (
	"net/http"
	"time"
)

type RetryTransport struct {
	Base          http.RoundTripper
	MaxRetries    int
	RetryStatuses map[int]struct{}
	Delay         time.Duration
}

func (t *RetryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	attempt := 0
	for {
		resp, err := t.Base.RoundTrip(req)
		if err != nil {
			return resp, err
		}

		if t.shouldRetry(resp.StatusCode) && attempt < t.MaxRetries {
			resp.Body.Close()

			time.Sleep(t.Delay * time.Second)

			attempt++
			continue
		}

		return resp, nil
	}
}

func (t *RetryTransport) shouldRetry(status int) bool {
	if t.RetryStatuses == nil {
		return false
	}
	_, ok := t.RetryStatuses[status]
	return ok
}
