package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetWeather(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()

		if q.Get("q") == "" || q.Get("appid") == "" || q.Get("units") == "" {
			http.Error(w, "Missing required parameters", http.StatusBadRequest)
			return
		}

		switch q.Get("q") {
		case "London":
			w.Header().Set("Content-Type", "application/json")
			if _, err := w.Write([]byte(`{
				"name": "London",
				"main": {"temp": 15.5, "feels_like": 14.0, "humidity": 80},
				"wind": {"speed": 4.5},
				"weather": [{"description": "cloudy", "id": 802}]
			}`)); err != nil {
				t.Errorf("failed to write response: %v", err)
			}
		case "NightCity":
			w.Header().Set("Content-Type", "application/json")
			if _, err := w.Write([]byte(`{
				"name": "NightCity",
				"main": {"temp": 55.0},
				"weather": [{"description": "clear sky", "id": 800, "icon": "01n"}]
			}`)); err != nil {
				t.Errorf("failed to write response: %v", err)
			}
		case "New York":
			w.Header().Set("Content-Type", "application/json")
			if _, err := w.Write([]byte(`{
				"name": "New York",
				"main": {"temp": 72.0},
				"weather": [{"description": "clear sky", "id": 800, "icon": "01d"}]
			}`)); err != nil {
				t.Errorf("failed to write response: %v", err)
			}
		case "EmptyWeather":
			w.Header().Set("Content-Type", "application/json")
			if _, err := w.Write([]byte(`{"main": {"temp": 10.0}, "weather": []}`)); err != nil {
				t.Errorf("failed to write response: %v", err)
			}
		case "MalformedJSON":
			w.Header().Set("Content-Type", "application/json")
			if _, err := w.Write([]byte(`{not-json`)); err != nil {
				t.Errorf("failed to write response: %v", err)
			}
		case "InvalidCity":
			http.Error(w, "City not found", http.StatusNotFound)
		default:
			w.Header().Set("Content-Type", "application/json")
			if _, err := w.Write([]byte(`{
				"main": {"temp": 25.0},
				"weather": [{"description": "sunny", "id": 800}]
			}`)); err != nil {
				t.Errorf("failed to write response: %v", err)
			}
		}
	}))
	defer server.Close()

	originalBaseURL := baseURL
	baseURL = server.URL
	defer func() { baseURL = originalBaseURL }()

	tests := []struct {
		name       string
		city       string
		units      string
		wantTemp   float64
		wantStatus string
		wantIcon   string
		wantErr    bool
	}{
		{
			name:       "Valid city London (fallback to ID)",
			city:       "London",
			units:      "metric",
			wantTemp:   15.5,
			wantStatus: "cloudy",
			wantIcon:   "☁️",
			wantErr:    false,
		},
		{
			name:       "Nighttime clear sky uses moon icon",
			city:       "NightCity",
			units:      "imperial",
			wantTemp:   55.0,
			wantStatus: "clear sky",
			wantIcon:   "🌙",
			wantErr:    false,
		},
		{
			name:       "Multi-word city New York",
			city:       "New York",
			units:      "imperial",
			wantTemp:   72.0,
			wantStatus: "clear sky",
			wantIcon:   "☀️",
			wantErr:    false,
		},
		{
			name:       "Empty weather array",
			city:       "EmptyWeather",
			units:      "metric",
			wantTemp:   10.0,
			wantStatus: "",
			wantIcon:   "",
			wantErr:    false,
		},
		{
			name:    "Malformed JSON response",
			city:    "MalformedJSON",
			units:   "metric",
			wantErr: true,
		},
		{
			name:    "Invalid city",
			city:    "InvalidCity",
			units:   "metric",
			wantErr: true,
		},
		{
			name:       "Default city",
			city:       "DefaultCity",
			units:      "imperial",
			wantTemp:   25.0,
			wantStatus: "sunny",
			wantIcon:   "☀️",
			wantErr:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotTemp, gotStatus, gotIcon, err := getWeather("test-api-key", tt.city, tt.units)
			if (err != nil) != tt.wantErr {
				t.Fatalf("getWeather() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if gotTemp != tt.wantTemp {
				t.Errorf("getWeather() gotTemp = %v, want %v", gotTemp, tt.wantTemp)
			}
			if gotStatus != tt.wantStatus {
				t.Errorf("getWeather() gotStatus = %v, want %v", gotStatus, tt.wantStatus)
			}
			if gotIcon != tt.wantIcon {
				t.Errorf("getWeather() gotIcon = %v, want %v", gotIcon, tt.wantIcon)
			}
		})
	}
}

func TestGetForecast(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(`{
			"list": [
				{"dt_txt": "2026-12-24 06:00:00", "main": {"temp": 35.0}, "weather": [{"description": "fog", "id": 741, "icon": "50d"}]},
				{"dt_txt": "2026-12-24 12:00:00", "main": {"temp": 52.0}, "weather": [{"description": "clear sky", "id": 800, "icon": "01d"}]},
				{"dt_txt": "2026-12-24 18:00:00", "main": {"temp": 44.0}, "weather": [{"description": "clear sky", "id": 800, "icon": "01n"}]},
				{"dt_txt": "2026-12-25 12:00:00", "main": {"temp": 48.0}, "weather": [{"description": "light rain", "id": 500, "icon": "10d"}]}
			]
		}`)); err != nil {
			t.Errorf("failed to write response: %v", err)
		}
	}))
	defer server.Close()

	orig := forecastURL
	forecastURL = server.URL
	defer func() { forecastURL = orig }()

	days, err := getForecast("test-key", "Knoxville", "imperial")
	if err != nil {
		t.Fatalf("getForecast() unexpected error: %v", err)
	}
	if len(days) != 2 {
		t.Fatalf("getForecast() len = %d, want 2", len(days))
	}
	if days[0].MinTemp != 35.0 || days[0].MaxTemp != 52.0 || days[0].Status != "clear sky" || days[0].Icon != "☀️" {
		t.Errorf("unexpected day[0]: %+v", days[0])
	}
	if days[1].Status != "light rain" || days[1].Icon != "🌦️" {
		t.Errorf("unexpected day[1]: %+v", days[1])
	}
}

func TestGetOneCallWeather(t *testing.T) {
	geoServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("q") == "Nowhere" {
			_, _ = w.Write([]byte(`[]`))
			return
		}
		_, _ = w.Write([]byte(`[{"name": "Knoxville", "state": "Tennessee", "country": "US", "lat": 35.96, "lon": -83.92}]`))
	}))
	defer geoServer.Close()

	oneCallServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("appid") == "unauthorized-key" {
			http.Error(w, "Invalid API key", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"current": {
				"temp": 70.0,
				"feels_like": 69.5,
				"humidity": 50,
				"wind_speed": 5.5,
				"uvi": 4.2,
				"weather": [{"description": "clear sky", "id": 800, "icon": "01n"}]
			},
			"daily": [
				{
					"dt": 1798070400,
					"moon_phase": 0.5,
					"pop": 0.25,
					"temp": {"min": 42.0, "max": 68.0},
					"weather": [{"description": "few clouds", "id": 801, "icon": "02d"}]
				}
			]
		}`))
	}))
	defer oneCallServer.Close()

	origGeo := geoURL
	origOneCall := oneCallURL
	geoURL = geoServer.URL
	oneCallURL = oneCallServer.URL
	defer func() {
		geoURL = origGeo
		oneCallURL = origOneCall
	}()

	t.Run("Happy path", func(t *testing.T) {
		curr, days, err := getOneCallWeather("valid-key", "Knoxville", "imperial")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if curr.City != "Knoxville, Tennessee, US" || curr.Icon != "🌙" || !curr.HasUVI || curr.UVI != 4.2 {
			t.Errorf("unexpected current: %+v", curr)
		}
		if curr.MoonEmoji != "🌕" || curr.MoonLabel != "Full Moon" {
			t.Errorf("unexpected moon: %s %s", curr.MoonEmoji, curr.MoonLabel)
		}
		if len(days) != 1 || days[0].Pop != 25.0 || days[0].Icon != "🌤️" {
			t.Errorf("unexpected daily: %+v", days)
		}
	})

	t.Run("Unauthorized returns helpful message", func(t *testing.T) {
		_, _, err := getOneCallWeather("unauthorized-key", "Knoxville", "imperial")
		if err == nil || !strings.Contains(err.Error(), "One Call API 3.0") {
			t.Errorf("expected One Call 3.0 unauthorized error, got: %v", err)
		}
	})

	t.Run("Unknown location", func(t *testing.T) {
		_, _, err := getOneCallWeather("valid-key", "Nowhere", "imperial")
		if err == nil || !strings.Contains(err.Error(), "could not find location") {
			t.Errorf("expected location not found error, got: %v", err)
		}
	})
}

func TestGetWeatherNetworkError(t *testing.T) {
	// Start and immediately close a local test server to force a connection error without real DNS lookups.
	server := httptest.NewServer(http.NewServeMux())
	closedURL := server.URL
	server.Close()

	originalBaseURL := baseURL
	baseURL = closedURL
	defer func() { baseURL = originalBaseURL }()

	const secretKey = "super-secret-api-key"
	_, _, _, err := getWeather(secretKey, "London", "metric")
	if err == nil {
		t.Fatal("getWeather() expected error for network failure, got nil")
	}
	if strings.Contains(err.Error(), secretKey) {
		t.Errorf("getWeather() error leaked API key: %v", err)
	}
}

func TestGetWeatherIcon(t *testing.T) {
	tests := []struct {
		code int
		want string
	}{
		{200, "⛈️"},
		{301, "💧"},
		{500, "🌧️"},
		{601, "❄️"},
		{741, "🌫️"},
		{800, "☀️"},
		{803, "☁️"},
		{999, ""},
	}

	for _, tt := range tests {
		if got := getWeatherIcon(tt.code); got != tt.want {
			t.Errorf("getWeatherIcon(%d) = %q, want %q", tt.code, got, tt.want)
		}
	}
}

func TestGetWeatherIconByCode(t *testing.T) {
	tests := []struct {
		code string
		want string
	}{
		{"01d", "☀️"},
		{"01n", "🌙"},
		{"02d", "🌤️"},
		{"02n", "☁️"},
		{"10d", "🌦️"},
		{"10n", "🌧️"},
		{"11d", "⛈️"},
		{"13n", "❄️"},
		{"50d", "🌫️"},
		{"unknown", ""},
	}

	for _, tt := range tests {
		if got := getWeatherIconByCode(tt.code); got != tt.want {
			t.Errorf("getWeatherIconByCode(%q) = %q, want %q", tt.code, got, tt.want)
		}
	}
}

func TestMoonPhaseEmoji(t *testing.T) {
	tests := []struct {
		fraction  float64
		wantEmoji string
		wantLabel string
	}{
		{0.0, "🌑", "New Moon"},
		{0.25, "🌓", "First Quarter"},
		{0.5, "🌕", "Full Moon"},
		{0.75, "🌗", "Last Quarter"},
	}

	for _, tt := range tests {
		emoji, label := moonPhaseEmoji(tt.fraction)
		if emoji != tt.wantEmoji || label != tt.wantLabel {
			t.Errorf("moonPhaseEmoji(%v) = (%q, %q), want (%q, %q)",
				tt.fraction, emoji, label, tt.wantEmoji, tt.wantLabel)
		}
	}
}
