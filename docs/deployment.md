# Deployment

## Container image

The `Dockerfile` uses two stages:

1. `golang:1.22-alpine` compiles a static binary (`CGO_ENABLED=0`, `-trimpath`, symbols stripped).
2. `gcr.io/distroless/static-debian12:nonroot` runs it: no shell, no package manager, CA certificates included, non-root user.

```bash
docker build -t weather-api-golang .
docker run --rm -p 8080:8080 -e CACHE_TTL=5m weather-api-golang
```

## Health checks

Point liveness and readiness probes at `GET /healthz`. For example, on Kubernetes:

```yaml
livenessProbe:
  httpGet: { path: /healthz, port: 8080 }
readinessProbe:
  httpGet: { path: /healthz, port: 8080 }
```

## Logs

Logs go to stdout as JSON, one line per request:

```json
{"time":"2026-12-20T21:15:02Z","level":"INFO","msg":"request","method":"GET","path":"/api/v1/weather/current","duration":"212ms"}
```

## Continuous integration

`.github/workflows/ci.yml` runs `go vet`, `go test -race` and a Docker build on every push and pull request. `.github/workflows/pages.yml` publishes this documentation.

## Data source terms

Open-Meteo is free for non-commercial use, up to 10,000 calls a day. Commercial use needs an [API subscription](https://open-meteo.com/en/pricing). The built-in cache keeps call volume low.
