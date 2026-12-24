package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
)

// Helper function to execute a command and capture its stdout and stderr.
func executeCommand(cmd *cobra.Command, args ...string) (string, string, error) {
	stdout := new(bytes.Buffer)
	stderr := new(bytes.Buffer)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return stdout.String(), stderr.String(), err
}

func TestCmdArgsValidation(t *testing.T) {
	original := getCurrentWeather
	defer func() { getCurrentWeather = original }()

	var gotCity string
	getCurrentWeather = func(apiKey, city, units string) (CurrentWeather, error) {
		gotCity = city
		return CurrentWeather{City: city, Temp: 68.0, Status: "clear sky", Icon: "☀️"}, nil
	}

	t.Setenv("OPENWEATHER_API_KEY", "test-api-key")

	tests := []struct {
		name        string
		defaultCity string
		args        []string
		wantCity    string
		wantError   bool
	}{
		{
			name:        "No arguments and no default city",
			defaultCity: "",
			args:        []string{},
			wantError:   true,
		},
		{
			name:        "No arguments with GWEATHER_DEFAULT_CITY",
			defaultCity: "Knoxville",
			args:        []string{},
			wantCity:    "Knoxville",
			wantError:   false,
		},
		{
			name:      "Single word city",
			args:      []string{"London"},
			wantCity:  "London",
			wantError: false,
		},
		{
			name:      "Multi-word city without quotes",
			args:      []string{"New", "York"},
			wantCity:  "New York",
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("GWEATHER_DEFAULT_CITY", tt.defaultCity)
			gotCity = ""
			cmd := newRootCmd()

			_, _, err := executeCommand(cmd, tt.args...)
			if (err != nil) != tt.wantError {
				t.Fatalf("Command execution error = %v, wantError %v", err, tt.wantError)
			}
			if !tt.wantError && gotCity != tt.wantCity {
				t.Errorf("Expected city %q, got %q", tt.wantCity, gotCity)
			}
		})
	}
}

func TestMetricFlag(t *testing.T) {
	original := getCurrentWeather
	defer func() { getCurrentWeather = original }()

	getCurrentWeather = func(apiKey, city, units string) (CurrentWeather, error) {
		if city != "TestCity" {
			t.Errorf("Expected city 'TestCity', got %q", city)
		}
		if units == "metric" {
			return CurrentWeather{City: city, Temp: 20.0, Status: "sunny", Icon: "☀️"}, nil
		}
		return CurrentWeather{City: city, Temp: 68.0, Status: "sunny", Icon: "☀️"}, nil
	}

	t.Setenv("OPENWEATHER_API_KEY", "test-api-key")

	tests := []struct {
		name       string
		args       []string
		wantOutput string
	}{
		{
			name:       "Default unit (imperial)",
			args:       []string{"TestCity"},
			wantOutput: "68.0°F [ ☀️ sunny ]\n",
		},
		{
			name:       "Metric unit with short flag",
			args:       []string{"-m", "TestCity"},
			wantOutput: "20.0°C [ ☀️ sunny ]\n",
		},
		{
			name:       "Metric unit with long flag",
			args:       []string{"--metric", "TestCity"},
			wantOutput: "20.0°C [ ☀️ sunny ]\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := newRootCmd()
			stdout, _, err := executeCommand(cmd, tt.args...)
			if err != nil {
				t.Fatalf("Command execution error = %v", err)
			}
			if stdout != tt.wantOutput {
				t.Errorf("Output mismatch.\nWanted: %q\nGot:    %q", tt.wantOutput, stdout)
			}
		})
	}
}

func TestNoEmojiFlag(t *testing.T) {
	original := getCurrentWeather
	defer func() { getCurrentWeather = original }()

	t.Setenv("OPENWEATHER_API_KEY", "test-api-key")

	tests := []struct {
		name       string
		args       []string
		icon       string
		wantOutput string
	}{
		{
			name:       "Short no-emoji flag",
			args:       []string{"-n", "Tokyo"},
			icon:       "☀️",
			wantOutput: "68.0°F [ sunny ]\n",
		},
		{
			name:       "Long no-emoji flag",
			args:       []string{"--no-emoji", "Tokyo"},
			icon:       "☀️",
			wantOutput: "68.0°F [ sunny ]\n",
		},
		{
			name:       "Empty icon omits extra space",
			args:       []string{"Tokyo"},
			icon:       "",
			wantOutput: "68.0°F [ sunny ]\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			getCurrentWeather = func(apiKey, city, units string) (CurrentWeather, error) {
				return CurrentWeather{City: city, Temp: 68.0, Status: "sunny", Icon: tt.icon}, nil
			}

			cmd := newRootCmd()
			stdout, _, err := executeCommand(cmd, tt.args...)
			if err != nil {
				t.Fatalf("Command execution error = %v", err)
			}
			if stdout != tt.wantOutput {
				t.Errorf("Output mismatch.\nWanted: %q\nGot:    %q", tt.wantOutput, stdout)
			}
		})
	}
}

func TestDetailsAndForecastFlags(t *testing.T) {
	origCurrent := getCurrentWeather
	origForecast := getForecast
	defer func() {
		getCurrentWeather = origCurrent
		getForecast = origForecast
	}()

	getCurrentWeather = func(apiKey, city, units string) (CurrentWeather, error) {
		return CurrentWeather{
			City:      "Knoxville",
			Temp:      72.5,
			FeelsLike: 74.0,
			Humidity:  55,
			WindSpeed: 6.2,
			Status:    "clear sky",
			Icon:      "☀️",
		}, nil
	}
	getForecast = func(apiKey, city, units string) ([]DailyForecast, error) {
		return []DailyForecast{
			{
				Date:    time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC),
				MinTemp: 40,
				MaxTemp: 62,
				Status:  "scattered clouds",
				Icon:    "☁️",
			},
		}, nil
	}

	t.Setenv("OPENWEATHER_API_KEY", "test-api-key")

	t.Run("Details flag", func(t *testing.T) {
		cmd := newRootCmd()
		stdout, _, err := executeCommand(cmd, "-d", "Knoxville")
		if err != nil {
			t.Fatalf("Command execution error = %v", err)
		}
		for _, want := range []string{"Knoxville: 72.5°F (feels like 74.0°F)", "Humidity: 55% | Wind: 6.2 mph"} {
			if !strings.Contains(stdout, want) {
				t.Errorf("Expected %q in output:\n%s", want, stdout)
			}
		}
	})

	t.Run("Forecast flag with metric", func(t *testing.T) {
		cmd := newRootCmd()
		stdout, _, err := executeCommand(cmd, "-f", "-m", "Knoxville")
		if err != nil {
			t.Fatalf("Command execution error = %v", err)
		}
		for _, want := range []string{"m/s", "Thu, Dec 24", "40°C / 62°C", "scattered clouds"} {
			if !strings.Contains(stdout, want) {
				t.Errorf("Expected %q in output:\n%s", want, stdout)
			}
		}
	})
}

func TestOneCallFlag(t *testing.T) {
	origOneCall := getOneCallWeather
	defer func() { getOneCallWeather = origOneCall }()

	getOneCallWeather = func(apiKey, city, units string) (CurrentWeather, []DailyForecast, error) {
		return CurrentWeather{
			City:      "Knoxville, Tennessee, US",
			Temp:      70.0,
			FeelsLike: 69.0,
			Humidity:  50,
			WindSpeed: 5.0,
			Status:    "clear sky",
			Icon:      "🌙",
			UVI:       3.2,
			HasUVI:    true,
			MoonEmoji: "🌕",
			MoonLabel: "Full Moon",
		}, []DailyForecast{
			{
				Date:    time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC),
				MinTemp: 45,
				MaxTemp: 65,
				Status:  "light rain",
				Icon:    "🌦️",
				Pop:     40,
				HasPop:  true,
			},
		}, nil
	}

	t.Setenv("OPENWEATHER_API_KEY", "test-api-key")

	cmd := newRootCmd()
	stdout, _, err := executeCommand(cmd, "-o", "Knoxville")
	if err != nil {
		t.Fatalf("Command execution error = %v", err)
	}
	for _, want := range []string{"Knoxville, Tennessee, US", "UV Index: 3.2", "🌕 Full Moon", "Precip", "40%"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("Expected %q in output:\n%s", want, stdout)
		}
	}

	cmdNoEmoji := newRootCmd()
	stdoutNoEmoji, _, err := executeCommand(cmdNoEmoji, "-o", "-n", "Knoxville")
	if err != nil {
		t.Fatalf("Command execution error = %v", err)
	}
	if strings.Contains(stdoutNoEmoji, "🌕") || strings.Contains(stdoutNoEmoji, "🌙") {
		t.Errorf("Expected no emojis in output, got:\n%s", stdoutNoEmoji)
	}
	if !strings.Contains(stdoutNoEmoji, "Full Moon") {
		t.Errorf("Expected moon label in output:\n%s", stdoutNoEmoji)
	}
}

func TestAPIKeyResolution(t *testing.T) {
	original := getCurrentWeather
	defer func() { getCurrentWeather = original }()

	var gotKey string
	getCurrentWeather = func(apiKey, city, units string) (CurrentWeather, error) {
		gotKey = apiKey
		return CurrentWeather{City: city, Temp: 70.0, Status: "clear", Icon: "☀️"}, nil
	}

	t.Run("Missing API key", func(t *testing.T) {
		t.Setenv("OPENWEATHER_API_KEY", "")
		cmd := newRootCmd()
		_, _, err := executeCommand(cmd, "London")
		if err == nil || !strings.Contains(err.Error(), "missing API key") {
			t.Errorf("Expected missing API key error, got: %v", err)
		}
	})

	t.Run("Flag overrides environment variable", func(t *testing.T) {
		t.Setenv("OPENWEATHER_API_KEY", "env-key")
		gotKey = ""
		cmd := newRootCmd()
		_, _, err := executeCommand(cmd, "-k", "flag-key", "London")
		if err != nil {
			t.Fatalf("Command execution error = %v", err)
		}
		if gotKey != "flag-key" {
			t.Errorf("Expected API key 'flag-key', got %q", gotKey)
		}
	})
}

func TestHelpFlag(t *testing.T) {
	t.Setenv("OPENWEATHER_API_KEY", "")
	cmd := newRootCmd()
	stdout, _, err := executeCommand(cmd, "--help")
	if err != nil {
		t.Fatalf("Expected no error for --help, got: %v", err)
	}
	if !strings.Contains(stdout, "gweather [city]") {
		t.Errorf("Expected usage in help output, got: %s", stdout)
	}
}
