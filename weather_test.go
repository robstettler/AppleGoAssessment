package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newMockNWSServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()

	mux.HandleFunc("/points/", func(w http.ResponseWriter, r *http.Request) {
		host := "http://" + r.Host
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"properties": map[string]string{
				"forecast": host + "/gridpoints/TEST/1,1/forecast",
			},
		})
	})

	mux.HandleFunc("/gridpoints/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"properties": map[string]any{
				"periods": []map[string]any{
					{"detailedForecast": "Clear, with a low around 55."},
				},
			},
		})
	})

	return httptest.NewServer(mux)
}

func TestWeatherClient_GetForecast(t *testing.T) {
	srv := newMockNWSServer(t)
	defer srv.Close()

	wc := NewWeatherClient(Config{NWSURL: srv.URL, UserAgent: "test/1.0"}, srv.Client())

	loc := Location{Name: "TestCity", Latitude: 40.0, Longitude: -105.0}
	forecast, err := wc.GetForecast(context.Background(), loc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if forecast != "Clear, with a low around 55." {
		t.Fatalf("expected 'Clear, with a low around 55.', got %q", forecast)
	}
}
