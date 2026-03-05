package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandler_WeatherHappyPath(t *testing.T) {
	locSrv, nwsSrv := newTestServers(t)
	defer locSrv.Close()
	defer nwsSrv.Close()

	cfg := testPoolConfig(locSrv.URL, nwsSrv.URL)
	wc := NewWeatherClient(cfg, nwsSrv.Client())
	pool := NewWeatherPool(cfg, locSrv.Client(), wc)

	handler := newWeatherHandler(pool)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	handler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var result string
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	expected := "The weather in PoolCity is: Clear, with a low around 55."
	if result != expected {
		t.Fatalf("expected %q, got %q", expected, result)
	}
}
