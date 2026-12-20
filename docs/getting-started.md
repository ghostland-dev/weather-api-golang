# Getting started

## Requirements

- **Docker** with Compose v2, or
- **Go 1.22** or newer

The service needs outbound HTTPS access to `geocoding-api.open-meteo.com` and `api.open-meteo.com`.

## Run with Docker

```bash
git clone https://github.com/ghostland-dev/weather-api-golang.git
cd weather-api-golang
docker compose up --build
```

## Run with Go

```bash
go run ./cmd/weather-api
```

Or build a binary:

```bash
go build -o weather-api ./cmd/weather-api
./weather-api
```

## Try it

Open http://localhost:8080 for the demo page, or use `curl`:

```bash
curl "http://localhost:8080/healthz"
curl "http://localhost:8080/api/v1/weather/current?city=Paris"
curl "http://localhost:8080/api/v1/weather/forecast?city=Paris&days=7"
```

## Configuration

| Variable    | Default | Description |
|-------------|---------|-------------|
| `PORT`      | `8080`  | Port the HTTP server listens on. |
| `CACHE_TTL` | `10m`   | How long geocoding and weather results stay in memory. Any Go duration (`30s`, `5m`, `1h`). `0` disables the cache. |

## Run the tests

```bash
go vet ./...
go test -race ./...
```

The tests start a fake Open-Meteo server with `httptest`, so they run offline.
