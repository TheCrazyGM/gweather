package main

import (
	"bytes"
	"strings"
	"testing"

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
	originalGetWeather := getWeather
	defer func() { getWeather = originalGetWeather }()

	var gotCity string
	getWeather = func(apiKey, city, units string) (float64, string, string, error) {
		gotCity = city
		return 68.0, "clear sky", "☀️", nil
	}

	t.Setenv("OPENWEATHER_API_KEY", "test-api-key")

	tests := []struct {
		name      string
		args      []string
		wantCity  string
		wantError bool
	}{
		{
			name:      "No arguments",
			args:      []string{},
			wantError: true,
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
	originalGetWeather := getWeather
	defer func() { getWeather = originalGetWeather }()

	getWeather = func(apiKey, city, units string) (float64, string, string, error) {
		if city != "TestCity" {
			t.Errorf("Expected city 'TestCity', got %q", city)
		}
		if units == "metric" {
			return 20.0, "sunny", "☀️", nil
		}
		return 68.0, "sunny", "☀️", nil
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
	originalGetWeather := getWeather
	defer func() { getWeather = originalGetWeather }()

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
			getWeather = func(apiKey, city, units string) (float64, string, string, error) {
				return 68.0, "sunny", tt.icon, nil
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

func TestAPIKeyResolution(t *testing.T) {
	originalGetWeather := getWeather
	defer func() { getWeather = originalGetWeather }()

	var gotKey string
	getWeather = func(apiKey, city, units string) (float64, string, string, error) {
		gotKey = apiKey
		return 70.0, "clear", "☀️", nil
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
