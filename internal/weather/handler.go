package weather

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

// Handler exposes the client over HTTP.
type Handler struct {
	Client *Client
}

// Routes registers the API routes on a new ServeMux.
func (h *Handler) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.health)
	mux.HandleFunc("GET /api/v1/weather/current", h.current)
	mux.HandleFunc("GET /api/v1/weather/forecast", h.forecast)
	return mux
}

type apiError struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrCityNotFound):
		writeJSON(w, http.StatusNotFound, apiError{err.Error()})
	default:
		writeJSON(w, http.StatusBadGateway, apiError{err.Error()})
	}
}

func cityParam(w http.ResponseWriter, r *http.Request) (string, bool) {
	city := strings.TrimSpace(r.URL.Query().Get("city"))
	if city == "" {
		writeJSON(w, http.StatusBadRequest, apiError{"query parameter 'city' is required"})
		return "", false
	}
	return city, true
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) current(w http.ResponseWriter, r *http.Request) {
	city, ok := cityParam(w, r)
	if !ok {
		return
	}
	cur, err := h.Client.Current(r.Context(), city)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cur)
}

func (h *Handler) forecast(w http.ResponseWriter, r *http.Request) {
	city, ok := cityParam(w, r)
	if !ok {
		return
	}
	days := 3
	if s := r.URL.Query().Get("days"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 16 {
			writeJSON(w, http.StatusBadRequest, apiError{"query parameter 'days' must be an integer between 1 and 16"})
			return
		}
		days = n
	}
	fc, err := h.Client.Forecast(r.Context(), city, days)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, fc)
}
