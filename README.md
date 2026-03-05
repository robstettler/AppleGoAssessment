# Random Weather Service

Returns the current weather forecast for a random US location, combining the [locations API](https://locations.patch3s.dev/api/) and the [NWS Weather API](https://www.weather.gov/documentation/services-web-api).

## Quick Start

```bash
go run .
# listening on :5001

curl http://localhost:5001
# "The weather in Scottsdale is: Sunny, with a high near 108."

curl http://localhost:5001/health
# {"status":"ok"}
```

## Testing

Not complete but each file has some kind of test coverage, before production increase this coverage.

```bash
go test -race ./...
```

## Configuration

All settings come from environment variables with sensible defaults:

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `5001` | Listen port |
| `LOCATION_URL` | `https://locations.patch3s.dev/api/random` | Location API endpoint |
| `NWS_BASE_URL` | `https://api.weather.gov` | NWS API base URL |
| `HTTP_TIMEOUT` | `10s` | Outbound request timeout |
| `RETRY_MAX` | `3` | Retry attempts for 429/5xx |
| `RETRY_BASE_DELAY` | `500ms` | Base delay for exponential backoff |
| `POOL_SIZE` | `20` | Prefetch pool capacity |
| `POOL_REFILL_AT` | `5` | Refill threshold |
| `POOL_POLL_INTERVAL` | `200ms` | How often to check pool level |
| `USER_AGENT` | `appleTakeHome/1.0 (contact@example.com)` | User-Agent for NWS |

## Design

### Prefetch Pool

The core optimization. Since the location API returns random results, traditional caching doesn't help. Instead, a background goroutine continuously runs the full pipeline — location fetch → NWS points lookup → NWS forecast fetch — and buffers completed results in a channel. Incoming requests pull a pre-computed result off the channel with zero upstream latency. If the pool is drained under burst load, the handler falls back to a synchronous fetch.

### Retry with Backoff

The HTTP client retries 429 and 5xx responses with exponential backoff + jitter, respecting `Retry-After` headers. 4xx errors are not retried. Response bodies are drained before retry to allow connection reuse.

### Graceful Shutdown

On SIGINT/SIGTERM: stop the prefetcher, stop cache cleanup goroutines, drain in-flight HTTP requests with a 10s deadline.

## Production Considerations

**Scaling** — The service is stateless. Run N replicas behind a load balancer; each instance maintains its own prefetch pool.

**Circuit breaking** — Not implemented, but under extended upstream outages a circuit breaker (e.g. `sony/gobreaker`) would fast-fail instead of piling up retries. The state machine is straightforward: closed → open → half-open.

**Observability** — Currently uses stdlib `log`. In production I'd add `slog` for structured JSON logging, Prometheus metrics (request latency, pool depth), and OpenTelemetry tracing across the upstream call chain.

**Rate limiting** — A reverse proxy or middleware layer could protect upstream APIs from abuse through our service.

## Project Structure

```
main.go           Entry point, wiring, graceful shutdown
config.go         Environment-based configuration
httpclient.go     Retry-aware HTTP client with backoff
location.go       Location fetching + prefetch pool
weather.go        NWS weather client
handler.go        HTTP handlers
*_test.go         Tests for each module
```
