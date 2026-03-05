package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type pointsResponse struct {
	Properties struct {
		Forecast string `json:"forecast"`
	} `json:"properties"`
}

type forecastResponse struct {
	Properties struct {
		Periods []struct {
			DetailedForecast string `json:"detailedForecast"`
		} `json:"periods"`
	} `json:"properties"`
}

// WeatherClient fetches forecasts from the NWS API.
type WeatherClient struct {
	cfg    Config
	client HTTPDoer
}

// NewWeatherClient creates a WeatherClient.
func NewWeatherClient(cfg Config, client HTTPDoer) *WeatherClient {
	return &WeatherClient{cfg: cfg, client: client}
}

// GetForecast returns the detailed forecast for a location.
func (wc *WeatherClient) GetForecast(ctx context.Context, loc Location) (string, error) {
	forecastURL, err := wc.getForecastURL(ctx, loc.Latitude, loc.Longitude)
	if err != nil {
		return "", err
	}
	return wc.fetchForecast(ctx, forecastURL)
}

func (wc *WeatherClient) getForecastURL(ctx context.Context, lat, lon float64) (string, error) {
	url := fmt.Sprintf("%s/points/%.4f,%.4f", wc.cfg.NWSURL, lat, lon)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("building points request: %w", err)
	}
	req.Header.Set("User-Agent", wc.cfg.UserAgent)
	req.Header.Set("Accept", "application/geo+json")

	resp, err := wc.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetching NWS points: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("NWS points API returned status %d", resp.StatusCode)
	}

	var pts pointsResponse
	if err := json.NewDecoder(resp.Body).Decode(&pts); err != nil {
		return "", fmt.Errorf("decoding points response: %w", err)
	}

	if pts.Properties.Forecast == "" {
		return "", errors.New("NWS points response missing forecast URL")
	}

	return pts.Properties.Forecast, nil
}

func (wc *WeatherClient) fetchForecast(ctx context.Context, forecastURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, forecastURL, nil)
	if err != nil {
		return "", fmt.Errorf("building forecast request: %w", err)
	}
	req.Header.Set("User-Agent", wc.cfg.UserAgent)
	req.Header.Set("Accept", "application/geo+json")

	resp, err := wc.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetching forecast: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("NWS forecast API returned status %d", resp.StatusCode)
	}

	var fc forecastResponse
	if err := json.NewDecoder(resp.Body).Decode(&fc); err != nil {
		return "", fmt.Errorf("decoding forecast response: %w", err)
	}

	if len(fc.Properties.Periods) == 0 {
		return "", errors.New("forecast contained no periods")
	}

	return fc.Properties.Periods[0].DetailedForecast, nil
}
