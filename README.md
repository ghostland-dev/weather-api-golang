# Weather API

[![CI](https://github.com/ghostland-dev/weather-api-golang/actions/workflows/ci.yml/badge.svg)](https://github.com/ghostland-dev/weather-api-golang/actions/workflows/ci.yml)
[![Docs](https://github.com/ghostland-dev/weather-api-golang/actions/workflows/pages.yml/badge.svg)](https://ghostland-dev.github.io/weather-api-golang/)
[![Go](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A small RESTful weather API written in Go. It resolves a city name, fetches current conditions and daily forecasts from [Open-Meteo](https://open-meteo.com) (free, no API key), caches the results in memory and returns clean JSON.

**Documentation:** https://ghostland-dev.github.io/weather-api-golang/

## Features

- `GET /api/v1/weather/current?city=Paris`: current temperature, humidity, wind and condition
- `GET /api/v1/weather/forecast?city=Paris&days=5`: daily min/max and condition for 1 to 16 days
- `GET /healthz`: liveness probe
- In-memory cache with a configurable TTL to spare the upstream API
- Request timeouts, graceful shutdown and structured JSON logs (`log/slog`)
- Standard library only: no third-party Go dependencies
- Distroless, non-root Docker image
- Built-in demo page at `/`

## Quick start

With Docker:

```bash
git clone https://github.com/ghostland-dev/weather-api-golang.git
cd weather-api-golang
docker compose up --build
```

With Go 1.22 or newer:

```bash
go run ./cmd/weather-api
```

Then open http://localhost:8080 or call the API:

```bash
curl "http://localhost:8080/api/v1/weather/current?city=Rouen"
```

```json
{
  "location": { "name": "Rouen", "country": "France", "latitude": 49.44313, "longitude": 1.09932, "timezone": "Europe/Paris" },
  "time": "2026-12-20T21:15",
  "temperature_c": 9,
  "humidity_pct": 86,
  "wind_speed_kmh": 17.3,
  "weather_code": 61,
  "condition": "Rain"
}
```

## Configuration

| Variable    | Default | Description                                   |
|-------------|---------|-----------------------------------------------|
| `PORT`      | `8080`  | HTTP port                                     |
| `CACHE_TTL` | `10m`   | Cache lifetime, as a Go duration (`0` disables it) |

## Project structure

```text
cmd/weather-api/     entry point: HTTP server, logging, graceful shutdown
internal/weather/    Open-Meteo client, cache, HTTP handlers and tests
web/static/          demo page embedded in the binary
docs/                documentation site (MkDocs Material)
```

## Development

```bash
go vet ./...
go test -race ./...
```

## Contributing

Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

Released under the [MIT License](LICENSE). Weather data is provided by [Open-Meteo](https://open-meteo.com) under CC BY 4.0.

## Author

**Ismail Mouyahada**, Software Engineer and DevSecOps
- [GitHub](https://github.com/ghostland-dev)
- [LinkedIn](https://www.linkedin.com/in/ismail-mouyahada/)
- [Website](https://www.ismail-mouyahada.com)
