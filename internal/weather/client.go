// Package weather fetches current conditions and daily forecasts from the
// Open-Meteo API (https://open-meteo.com), which needs no API key.
package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Default upstream endpoints. They can be overridden for tests.
const (
	DefaultGeocodingURL = "https://geocoding-api.open-meteo.com/v1/search"
	DefaultForecastURL  = "https://api.open-meteo.com/v1/forecast"
)

// ErrCityNotFound is returned when the geocoding API knows no such city.
var ErrCityNotFound = errors.New("city not found")

// Location is a resolved city.
type Location struct {
	Name      string  `json:"name"`
	Country   string  `json:"country"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timezone  string  `json:"timezone"`
}

// Current holds the current conditions for a location.
type Current struct {
	Location     Location `json:"location"`
	Time         string   `json:"time"`
	TemperatureC float64  `json:"temperature_c"`
	HumidityPct  float64  `json:"humidity_pct"`
	WindSpeedKmh float64  `json:"wind_speed_kmh"`
	WeatherCode  int      `json:"weather_code"`
	Condition    string   `json:"condition"`
}

// Day is one day of a forecast.
type Day struct {
	Date        string  `json:"date"`
	MinC        float64 `json:"min_c"`
	MaxC        float64 `json:"max_c"`
	WeatherCode int     `json:"weather_code"`
	Condition   string  `json:"condition"`
}

// Forecast is a multi-day forecast for a location.
type Forecast struct {
	Location Location `json:"location"`
	Days     []Day    `json:"days"`
}

// Client talks to Open-Meteo and caches results in memory.
type Client struct {
	HTTP         *http.Client
	GeocodingURL string
	ForecastURL  string
	CacheTTL     time.Duration

	mu    sync.Mutex
	cache map[string]cacheEntry
}

type cacheEntry struct {
	value   any
	expires time.Time
}

// NewClient returns a client with sensible defaults: a 10 second timeout
// and a 10 minute cache.
func NewClient() *Client {
	return &Client{
		HTTP:         &http.Client{Timeout: 10 * time.Second},
		GeocodingURL: DefaultGeocodingURL,
		ForecastURL:  DefaultForecastURL,
		CacheTTL:     10 * time.Minute,
	}
}

func (c *Client) cached(key string) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.cache[key]
	if !ok || time.Now().After(e.expires) {
		return nil, false
	}
	return e.value, true
}

func (c *Client) store(key string, v any) {
	if c.CacheTTL <= 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cache == nil {
		c.cache = make(map[string]cacheEntry)
	}
	c.cache[key] = cacheEntry{value: v, expires: time.Now().Add(c.CacheTTL)}
}

func (c *Client) getJSON(ctx context.Context, endpoint string, q url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("upstream request failed: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("upstream returned %s", res.Status)
	}
	return json.NewDecoder(res.Body).Decode(out)
}

// Geocode resolves a city name to coordinates.
func (c *Client) Geocode(ctx context.Context, city string) (Location, error) {
	key := "geo:" + strings.ToLower(city)
	if v, ok := c.cached(key); ok {
		return v.(Location), nil
	}
	var body struct {
		Results []struct {
			Name      string  `json:"name"`
			Country   string  `json:"country"`
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
			Timezone  string  `json:"timezone"`
		} `json:"results"`
	}
	q := url.Values{"name": {city}, "count": {"1"}, "language": {"en"}, "format": {"json"}}
	if err := c.getJSON(ctx, c.GeocodingURL, q, &body); err != nil {
		return Location{}, err
	}
	if len(body.Results) == 0 {
		return Location{}, ErrCityNotFound
	}
	r := body.Results[0]
	loc := Location{Name: r.Name, Country: r.Country, Latitude: r.Latitude, Longitude: r.Longitude, Timezone: r.Timezone}
	c.store(key, loc)
	return loc, nil
}

// Current returns the current conditions for a city.
func (c *Client) Current(ctx context.Context, city string) (Current, error) {
	loc, err := c.Geocode(ctx, city)
	if err != nil {
		return Current{}, err
	}
	key := fmt.Sprintf("cur:%.4f,%.4f", loc.Latitude, loc.Longitude)
	if v, ok := c.cached(key); ok {
		return v.(Current), nil
	}
	var body struct {
		Current struct {
			Time        string  `json:"time"`
			Temperature float64 `json:"temperature_2m"`
			Humidity    float64 `json:"relative_humidity_2m"`
			WindSpeed   float64 `json:"wind_speed_10m"`
			WeatherCode int     `json:"weather_code"`
		} `json:"current"`
	}
	q := url.Values{
		"latitude":  {fmt.Sprint(loc.Latitude)},
		"longitude": {fmt.Sprint(loc.Longitude)},
		"current":   {"temperature_2m,relative_humidity_2m,wind_speed_10m,weather_code"},
		"timezone":  {"auto"},
	}
	if err := c.getJSON(ctx, c.ForecastURL, q, &body); err != nil {
		return Current{}, err
	}
	cur := Current{
		Location:     loc,
		Time:         body.Current.Time,
		TemperatureC: body.Current.Temperature,
		HumidityPct:  body.Current.Humidity,
		WindSpeedKmh: body.Current.WindSpeed,
		WeatherCode:  body.Current.WeatherCode,
		Condition:    Describe(body.Current.WeatherCode),
	}
	c.store(key, cur)
	return cur, nil
}

// Forecast returns a daily forecast of 1 to 16 days for a city.
func (c *Client) Forecast(ctx context.Context, city string, days int) (Forecast, error) {
	if days < 1 || days > 16 {
		return Forecast{}, fmt.Errorf("days must be between 1 and 16")
	}
	loc, err := c.Geocode(ctx, city)
	if err != nil {
		return Forecast{}, err
	}
	key := fmt.Sprintf("fc:%.4f,%.4f:%d", loc.Latitude, loc.Longitude, days)
	if v, ok := c.cached(key); ok {
		return v.(Forecast), nil
	}
	var body struct {
		Daily struct {
			Time        []string  `json:"time"`
			WeatherCode []int     `json:"weather_code"`
			Max         []float64 `json:"temperature_2m_max"`
			Min         []float64 `json:"temperature_2m_min"`
		} `json:"daily"`
	}
	q := url.Values{
		"latitude":      {fmt.Sprint(loc.Latitude)},
		"longitude":     {fmt.Sprint(loc.Longitude)},
		"daily":         {"weather_code,temperature_2m_max,temperature_2m_min"},
		"forecast_days": {fmt.Sprint(days)},
		"timezone":      {"auto"},
	}
	if err := c.getJSON(ctx, c.ForecastURL, q, &body); err != nil {
		return Forecast{}, err
	}
	d := body.Daily
	n := min(len(d.Time), len(d.WeatherCode), len(d.Max), len(d.Min))
	fc := Forecast{Location: loc, Days: make([]Day, 0, n)}
	for i := 0; i < n; i++ {
		fc.Days = append(fc.Days, Day{
			Date:        d.Time[i],
			MinC:        d.Min[i],
			MaxC:        d.Max[i],
			WeatherCode: d.WeatherCode[i],
			Condition:   Describe(d.WeatherCode[i]),
		})
	}
	c.store(key, fc)
	return fc, nil
}

// Describe turns a WMO weather code into a short English label.
func Describe(code int) string {
	switch {
	case code == 0:
		return "Clear sky"
	case code <= 2:
		return "Partly cloudy"
	case code == 3:
		return "Overcast"
	case code == 45 || code == 48:
		return "Fog"
	case code >= 51 && code <= 57:
		return "Drizzle"
	case code >= 61 && code <= 67:
		return "Rain"
	case code >= 71 && code <= 77:
		return "Snow"
	case code >= 80 && code <= 82:
		return "Rain showers"
	case code == 85 || code == 86:
		return "Snow showers"
	case code >= 95:
		return "Thunderstorm"
	default:
		return "Unknown"
	}
}
