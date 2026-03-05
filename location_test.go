package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func newTestServers(t *testing.T) (locSrv, nwsSrv *httptest.Server) {
	t.Helper()
	locSrv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"locations":[{"name":"PoolCity","latitude":40.0,"longitude":-105.0}]}`)
	}))
	nwsSrv = newMockNWSServer(t)
	return locSrv, nwsSrv
}

func testPoolConfig(locURL, nwsURL string) Config {
	return Config{
		LocationURL:      locURL,
		NWSURL:           nwsURL,
		PoolSize:         5,
		RefillAt:         2,
		PoolPollInterval: 50 * time.Millisecond,
		UserAgent:        "test/1.0",
		HTTPTimeout:      5 * time.Second,
	}
}

func TestWeatherPool_GetResultFromPool(t *testing.T) {
	locSrv, nwsSrv := newTestServers(t)
	defer locSrv.Close()
	defer nwsSrv.Close()

	cfg := testPoolConfig(locSrv.URL, nwsSrv.URL)
	wc := NewWeatherClient(cfg, nwsSrv.Client())
	pool := NewWeatherPool(cfg, locSrv.Client(), wc)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pool.Start(ctx)
	defer pool.Stop()

	// Give the prefetcher a moment to fill.
	time.Sleep(200 * time.Millisecond)

	r, err := pool.GetResult(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.locationName != "PoolCity" {
		t.Fatalf("expected PoolCity, got %q", r.locationName)
	}
	if r.forecast != "Clear, with a low around 55." {
		t.Fatalf("unexpected forecast: %q", r.forecast)
	}
}
