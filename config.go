package main

import (
	"os"
	"strconv"
	"time"
)

// Config holds service configuration loaded from environment variables.
type Config struct {
	Port             string
	LocationURL      string
	NWSURL           string
	HTTPTimeout      time.Duration
	MaxIdleConns     int
	MaxConnsPerHost  int
	RetryMax         int
	RetryBaseDelay   time.Duration
	PoolSize         int
	RefillAt         int
	PoolPollInterval time.Duration
	UserAgent        string
}

// LoadConfig reads config from env vars with sensible defaults.
func LoadConfig() Config {
	return Config{
		Port:             envOrDefault("PORT", "5001"),
		LocationURL:      envOrDefault("LOCATION_URL", "https://locations.patch3s.dev/api/random"),
		NWSURL:           envOrDefault("NWS_BASE_URL", "https://api.weather.gov"),
		HTTPTimeout:      envDurationOrDefault("HTTP_TIMEOUT", 10*time.Second),
		MaxIdleConns:     envIntOrDefault("MAX_IDLE_CONNS", 100),
		MaxConnsPerHost:  envIntOrDefault("MAX_CONNS_PER_HOST", 10),
		RetryMax:         envIntOrDefault("RETRY_MAX", 3),
		RetryBaseDelay:   envDurationOrDefault("RETRY_BASE_DELAY", 500*time.Millisecond),
		PoolSize:         envIntOrDefault("POOL_SIZE", 20),
		RefillAt:         envIntOrDefault("POOL_REFILL_AT", 5),
		PoolPollInterval: envDurationOrDefault("POOL_POLL_INTERVAL", 200*time.Millisecond),
		UserAgent:        envOrDefault("USER_AGENT", "appleTakeHome/1.0 (contact@example.com)"),
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envIntOrDefault(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func envDurationOrDefault(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
