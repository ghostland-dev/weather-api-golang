# Weather API

A small RESTful weather API written in Go. Give it a city name and it returns current conditions or a daily forecast as clean JSON, using [Open-Meteo](https://open-meteo.com) as the data source.

<div class="grid cards" markdown>

- **No API key**

    Open-Meteo is free for non-commercial use, so the service runs as soon as you start it.

- **Standard library only**

    Routing, logging, caching and embedding all use Go 1.22's standard library.

- **Built for production**

    Timeouts, graceful shutdown, JSON logs, a health check and a distroless non-root image.

- **Tested**

    Handlers are tested against a fake upstream server, including validation and caching.

</div>

## At a glance

```bash
docker compose up --build
curl "http://localhost:8080/api/v1/weather/forecast?city=Tokyo&days=2"
```

```json
{
  "location": { "name": "Tokyo", "country": "Japan", "latitude": 35.6895, "longitude": 139.69171, "timezone": "Asia/Tokyo" },
  "days": [
    { "date": "2026-12-21", "min_c": 0.7, "max_c": 4.4, "weather_code": 55, "condition": "Drizzle" },
    { "date": "2026-12-22", "min_c": -0.7, "max_c": 9.1, "weather_code": 0, "condition": "Clear sky" }
  ]
}
```

## Where to go next

- [Getting started](getting-started.md): run it locally with Docker or Go.
- [API reference](api-reference.md): every endpoint, parameter and error.
- [Architecture](architecture.md): how a request flows through the service.
- [Deployment](deployment.md): container image and configuration.
