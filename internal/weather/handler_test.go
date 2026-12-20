package weather

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// fakeUpstream serves canned Open-Meteo responses and counts calls.
func fakeUpstream(t *testing.T) (*httptest.Server, *int32) {
	t.Helper()
	var calls int32
	mux := http.NewServeMux()
	mux.HandleFunc("/geo", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		if r.URL.Query().Get("name") == "Atlantis" {
			_, _ = w.Write([]byte(`{}`))
			return
		}
		_, _ = w.Write([]byte(`{"results":[{"name":"Paris","country":"France","latitude":48.85,"longitude":2.35,"timezone":"Europe/Paris"}]}`))
	})
	mux.HandleFunc("/forecast", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		if r.URL.Query().Get("current") != "" {
			_, _ = w.Write([]byte(`{"current":{"time":"2026-12-20T12:00","temperature_2m":8.7,"relative_humidity_2m":85,"wind_speed_10m":16.9,"weather_code":61}}`))
			return
		}
		_, _ = w.Write([]byte(`{"daily":{"time":["2026-12-20","2026-12-21"],"weather_code":[0,95],"temperature_2m_max":[9.4,10.1],"temperature_2m_min":[4.0,5.2]}}`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, &calls
}

func newTestHandler(t *testing.T) (http.Handler, *int32) {
	srv, calls := fakeUpstream(t)
	c := NewClient()
	c.GeocodingURL = srv.URL + "/geo"
	c.ForecastURL = srv.URL + "/forecast"
	c.CacheTTL = time.Minute
	return (&Handler{Client: c}).Routes(), calls
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestCurrent(t *testing.T) {
	h, _ := newTestHandler(t)
	rec := get(t, h, "/api/v1/weather/current?city=Paris")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
	var cur Current
	if err := json.Unmarshal(rec.Body.Bytes(), &cur); err != nil {
		t.Fatal(err)
	}
	if cur.Location.Name != "Paris" || cur.TemperatureC != 8.7 || cur.Condition != "Rain" {
		t.Fatalf("unexpected payload: %+v", cur)
	}
}

func TestForecast(t *testing.T) {
	h, _ := newTestHandler(t)
	rec := get(t, h, "/api/v1/weather/forecast?city=Paris&days=2")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
	var fc Forecast
	if err := json.Unmarshal(rec.Body.Bytes(), &fc); err != nil {
		t.Fatal(err)
	}
	if len(fc.Days) != 2 || fc.Days[1].Condition != "Thunderstorm" {
		t.Fatalf("unexpected payload: %+v", fc)
	}
}

func TestValidation(t *testing.T) {
	h, _ := newTestHandler(t)
	cases := map[string]int{
		"/api/v1/weather/current":                      http.StatusBadRequest,
		"/api/v1/weather/forecast?city=Paris&days=0":   http.StatusBadRequest,
		"/api/v1/weather/forecast?city=Paris&days=abc": http.StatusBadRequest,
		"/api/v1/weather/current?city=Atlantis":        http.StatusNotFound,
		"/healthz":                                     http.StatusOK,
	}
	for path, want := range cases {
		if got := get(t, h, path).Code; got != want {
			t.Errorf("%s: status = %d, want %d", path, got, want)
		}
	}
}

func TestCache(t *testing.T) {
	h, calls := newTestHandler(t)
	get(t, h, "/api/v1/weather/current?city=Paris")
	first := atomic.LoadInt32(calls)
	get(t, h, "/api/v1/weather/current?city=paris")
	if got := atomic.LoadInt32(calls); got != first {
		t.Fatalf("second request hit upstream: %d calls, want %d", got, first)
	}
}
