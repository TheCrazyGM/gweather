package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
)

func newRootCmd() *cobra.Command {
	var metric bool
	var apiKeyFlag string
	var noEmoji bool

	cmd := &cobra.Command{
		Use:           "gweather [city]",
		Short:         "Get the current weather for a specified city",
		Args:          cobra.MinimumNArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			apiKey := apiKeyFlag
			if apiKey == "" {
				apiKey = os.Getenv("OPENWEATHER_API_KEY")
				if apiKey == "" {
					return fmt.Errorf("missing API key")
				}
			}

			city := strings.Join(args, " ")
			units := "imperial"
			if metric {
				units = "metric"
			}

			temp, status, icon, err := getWeather(apiKey, city, units)
			if err != nil {
				return err
			}

			unit := "F"
			if metric {
				unit = "C"
			}

			out := cmd.OutOrStdout()
			if noEmoji || icon == "" {
				_, err = fmt.Fprintf(out, "%.1f°%s [ %s ]\n", temp, unit, status)
			} else {
				_, err = fmt.Fprintf(out, "%.1f°%s [ %s %s ]\n", temp, unit, icon, status)
			}
			return err
		},
	}

	cmd.Flags().BoolVarP(&metric, "metric", "m", false, "Use metric units (default is imperial)")
	cmd.Flags().StringVarP(&apiKeyFlag, "api-key", "k", "", "OpenWeather API key")
	cmd.Flags().BoolVarP(&noEmoji, "no-emoji", "n", false, "Disable emoji icons in output")

	return cmd
}

// main is the entry point for the weather CLI tool, handling argument parsing, environment variable loading, and output formatting to display the current weather for a specified city.
func main() {
	// Load .env file but ignore if it does not exist; warn on other errors
	if err := godotenv.Load(); err != nil {
		if !os.IsNotExist(err) {
			fmt.Fprintln(os.Stderr, "Warning: error loading .env file:", err)
		}
	}

	cmd := newRootCmd()
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
