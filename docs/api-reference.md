# API reference

Base URL: `http://localhost:8080`. All responses are JSON.

## `GET /api/v1/weather/current`

Current conditions for a city.

| Query parameter | Required | Description |
|-----------------|----------|-------------|
| `city`          | yes      | City name, for example `Paris` or `New York`. The first geocoding match is used. |

```bash
curl "http://localhost:8080/api/v1/weather/current?city=Rouen"
```

```json
{
  "location": {
    "name": "Rouen",
    "country": "France",
    "latitude": 49.44313,
    "longitude": 1.09932,
    "timezone": "Europe/Paris"
  },
  "time": "2026-12-20T21:15",
  "temperature_c": 9,
  "humidity_pct": 86,
  "wind_speed_kmh": 17.3,
  "weather_code": 61,
  "condition": "Rain"
}
```

`time` is local time at the location. `weather_code` is a [WMO weather code](https://open-meteo.com/en/docs#weather_variable_documentation); `condition` is its English label.

## `GET /api/v1/weather/forecast`

Daily forecast for a city.

| Query parameter | Required | Default | Description |
|-----------------|----------|---------|-------------|
| `city`          | yes      |         | City name. |
| `days`          | no       | `3`     | Number of days, from `1` to `16`. |

```bash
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

## `GET /healthz`

Liveness probe. Returns `{"status":"ok"}` with status `200`. It does not call Open-Meteo.

## Errors

Errors use a single shape:

```json
{ "error": "query parameter 'city' is required" }
```

| Status | When |
|--------|------|
| `400 Bad Request` | `city` is missing, or `days` is not an integer between 1 and 16. |
| `404 Not Found`   | No city matches the name. |
| `502 Bad Gateway` | Open-Meteo could not be reached or returned an error. |

## Weather conditions

| WMO codes | `condition` |
|-----------|-------------|
| 0         | Clear sky |
| 1, 2      | Partly cloudy |
| 3         | Overcast |
| 45, 48    | Fog |
| 51 to 57     | Drizzle |
| 61 to 67     | Rain |
| 71 to 77     | Snow |
| 80 to 82     | Rain showers |
| 85, 86    | Snow showers |
| 95 to 99     | Thunderstorm |
