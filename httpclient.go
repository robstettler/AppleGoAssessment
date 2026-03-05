package main

import (
	"io"
	"math"
	"math/rand/v2"
	"net"
	"net/http"
	"strconv"
	"time"
)

// HTTPDoer abstracts *http.Client for testability.
type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

// RetryClient wraps an HTTPDoer with retry on transient failures.
type RetryClient struct {
	client    HTTPDoer
	maxRetry  int
	baseDelay time.Duration
}

// NewRetryClient creates a RetryClient.
func NewRetryClient(client HTTPDoer, maxRetry int, baseDelay time.Duration) *RetryClient {
	return &RetryClient{
		client:    client,
		maxRetry:  maxRetry,
		baseDelay: baseDelay,
	}
}

// Do executes the request, retrying on 429/5xx with exponential backoff.
func (rc *RetryClient) Do(req *http.Request) (*http.Response, error) {
	var resp *http.Response
	var err error

	for attempt := 0; attempt <= rc.maxRetry; attempt++ {
		resp, err = rc.client.Do(req)
		if err != nil {
			return nil, err
		}

		if !isRetryable(resp.StatusCode) {
			return resp, nil
		}

		if attempt == rc.maxRetry {
			return resp, nil
		}

		delay := rc.backoffDelay(attempt, resp)

		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()

		select {
		case <-req.Context().Done():
			return nil, req.Context().Err()
		case <-time.After(delay):
		}
	}

	return resp, err
}

func isRetryable(status int) bool {
	return status == http.StatusTooManyRequests || status >= 500
}

func (rc *RetryClient) backoffDelay(attempt int, resp *http.Response) time.Duration {
	if resp.StatusCode == http.StatusTooManyRequests {
		if ra := resp.Header.Get("Retry-After"); ra != "" {
			if secs, err := strconv.Atoi(ra); err == nil {
				return time.Duration(secs) * time.Second
			}
		}
	}

	backoff := float64(rc.baseDelay) * math.Pow(2, float64(attempt))
	jitter := rand.Float64() * 0.5 * backoff
	return time.Duration(backoff + jitter)
}

// NewHTTPClient creates a tuned *http.Client for production use.
func NewHTTPClient(cfg Config) *http.Client {
	return &http.Client{
		Timeout: cfg.HTTPTimeout,
		Transport: &http.Transport{
			MaxIdleConns:        cfg.MaxIdleConns,
			MaxConnsPerHost:     cfg.MaxConnsPerHost,
			IdleConnTimeout:     90 * time.Second,
			TLSHandshakeTimeout: 5 * time.Second,
			DialContext: (&net.Dialer{
				Timeout:   5 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
		},
	}
}
