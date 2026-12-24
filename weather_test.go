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
				"main": {"temp": 15.5},
				"weather": [{"description": "cloudy", "id": 802}]
			}`)); err != nil {
				t.Errorf("failed to write response: %v", err)
			}
		case "New York":
			w.Header().Set("Content-Type", "application/json")
			if _, err := w.Write([]byte(`{
				"main": {"temp": 72.0},
				"weather": [{"description": "clear sky", "id": 800}]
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
			name:       "Valid city London",
			city:       "London",
			units:      "metric",
			wantTemp:   15.5,
			wantStatus: "cloudy",
			wantIcon:   "☁️",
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
