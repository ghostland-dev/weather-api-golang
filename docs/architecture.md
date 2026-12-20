# Architecture

## Request flow

```mermaid
sequenceDiagram
    participant C as Client
    participant H as HTTP handler
    participant K as In-memory cache
    participant G as Open-Meteo geocoding
    participant F as Open-Meteo forecast
    C->>H: GET /api/v1/weather/current?city=Paris
    H->>K: city coordinates cached?
    alt not cached
        H->>G: search?name=Paris
        G-->>H: latitude, longitude, timezone
    end
    H->>K: weather for these coordinates cached?
    alt not cached
        H->>F: forecast?current=...
        F-->>H: current conditions
    end
    H-->>C: 200 JSON
```

## Packages

| Path | Role |
|------|------|
| `cmd/weather-api` | Reads configuration, wires the handler, serves the demo page, logs requests and shuts down cleanly on `SIGINT`/`SIGTERM`. |
| `internal/weather` | `Client` calls Open-Meteo and caches results. `Handler` validates input, maps errors to status codes and writes JSON. |
| `web` | Embeds `web/static/index.html` in the binary with `go:embed`. |

## Design choices

- **Standard library only.** Go 1.22's `ServeMux` supports method and path patterns (`GET /api/v1/weather/current`), so no router is needed.
- **Two-level cache.** City lookups and weather results are cached separately, keyed by lower-cased city name and by coordinates. Two spellings of one city share the weather entry.
- **Injectable upstream URLs.** `Client.GeocodingURL` and `Client.ForecastURL` can point at a test server, which keeps tests fast and offline.
- **Bounded waits.** The outbound HTTP client has a 10 second timeout, and the server sets read-header, write and idle timeouts.

## Limitations

- The cache lives in process memory: each replica has its own, and it empties on restart. Put Redis behind `Client` if you need a shared cache.
- The first geocoding match wins. Ambiguous names such as `Springfield` resolve to the most populated match.
