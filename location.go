package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// Location represents a named geographic point.
type Location struct {
	Name      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type locationResponse struct {
	Locations []Location `json:"locations"`
}

type weatherResult struct {
	locationName string
	forecast     string
}

// WeatherPool prefetches the full location+weather pipeline in the background.
type WeatherPool struct {
	cfg           Config
	httpClient    HTTPDoer
	weatherClient *WeatherClient
	pool          chan weatherResult
	stop          chan struct{}
	wg            sync.WaitGroup
}

// NewWeatherPool creates a pool that pre-computes weather results.
func NewWeatherPool(cfg Config, httpClient HTTPDoer, weatherClient *WeatherClient) *WeatherPool {
	return &WeatherPool{
		cfg:           cfg,
		httpClient:    httpClient,
		weatherClient: weatherClient,
		pool:          make(chan weatherResult, cfg.PoolSize),
		stop:          make(chan struct{}),
	}
}

func (wp *WeatherPool) Start(ctx context.Context) {
	wp.wg.Add(1)
	go wp.prefetchLoop(ctx)
}

func (wp *WeatherPool) Stop() {
	close(wp.stop)
	wp.wg.Wait()
}

// GetResult returns a pre-computed result or falls back to a synchronous fetch.
func (wp *WeatherPool) GetResult(ctx context.Context) (weatherResult, error) {
	select {
	case r := <-wp.pool:
		return r, nil
	default:
		return wp.fetchOne(ctx)
	}
}

func (wp *WeatherPool) prefetchLoop(ctx context.Context) {
	defer wp.wg.Done()
	wp.refill(ctx)

	ticker := time.NewTicker(wp.cfg.PoolPollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-wp.stop:
			return
		case <-ctx.Done():
			return
		case <-ticker.C:
			if len(wp.pool) <= wp.cfg.RefillAt {
				wp.refill(ctx)
			}
		}
	}
}

func (wp *WeatherPool) refill(ctx context.Context) {
	need := wp.cfg.PoolSize - len(wp.pool)
	if need <= 0 {
		return
	}

	var wg sync.WaitGroup
	for range need {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := wp.fetchOne(ctx)
			if err != nil {
				log.Printf("prefetch error: %v", err)
				return
			}
			select {
			case wp.pool <- r:
			default:
			}
		}()
	}
	wg.Wait()
}

func (wp *WeatherPool) fetchOne(ctx context.Context) (weatherResult, error) {
	loc, err := wp.fetchLocation(ctx)
	if err != nil {
		return weatherResult{}, err
	}

	forecast, err := wp.weatherClient.GetForecast(ctx, loc)
	if err != nil {
		return weatherResult{}, fmt.Errorf("forecast for %s: %w", loc.Name, err)
	}

	return weatherResult{locationName: loc.Name, forecast: forecast}, nil
}

func (wp *WeatherPool) fetchLocation(ctx context.Context) (Location, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, wp.cfg.LocationURL, nil)
	if err != nil {
		return Location{}, fmt.Errorf("building location request: %w", err)
	}

	resp, err := wp.httpClient.Do(req)
	if err != nil {
		return Location{}, fmt.Errorf("fetching location: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Location{}, fmt.Errorf("location service returned status %d", resp.StatusCode)
	}

	var locResp locationResponse
	if err := json.NewDecoder(resp.Body).Decode(&locResp); err != nil {
		return Location{}, fmt.Errorf("decoding location response: %w", err)
	}

	if len(locResp.Locations) == 0 {
		return Location{}, errors.New("location service returned no locations")
	}

	return locResp.Locations[0], nil
}
