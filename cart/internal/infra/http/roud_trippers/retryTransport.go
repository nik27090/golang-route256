package roud_trippers

import (
	"bytes"
	"context"
	"io"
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
	var bodyBytes []byte
	if req.Body != nil && req.GetBody == nil {
		var err error
		bodyBytes, err = io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		req.Body = io.NopCloser(bytes.NewReader(bodyBytes))
	}

	attempt := 0
	for {
		if attempt > 0 && req.Body != nil {
			if req.GetBody != nil {
				b, err := req.GetBody()
				if err != nil {
					return nil, err
				}
				req.Body = b
			} else {
				req.Body = io.NopCloser(bytes.NewReader(bodyBytes))
			}
		}

		resp, err := t.Base.RoundTrip(req)
		if err != nil {
			return resp, err
		}

		if t.shouldRetry(resp.StatusCode) && attempt < t.MaxRetries {
			resp.Body.Close()

			if err := sleepWithContext(req.Context(), t.Delay); err != nil {
				return nil, err
			}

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

func sleepWithContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
