package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
)

func formatCondition(icon, status string, noEmoji bool) string {
	if noEmoji || icon == "" {
		return status
	}
	return icon + " " + status
}

func printDetails(out io.Writer, w CurrentWeather, metric, noEmoji bool) error {
	tempUnit := "F"
	windUnit := "mph"
	if metric {
		tempUnit = "C"
		windUnit = "m/s"
	}

	cond := formatCondition(w.Icon, w.Status, noEmoji)
	if _, err := fmt.Fprintf(out, "%s: %.1f°%s (feels like %.1f°%s) [ %s ]\n",
		w.City, w.Temp, tempUnit, w.FeelsLike, tempUnit, cond); err != nil {
		return err
	}

	meta := fmt.Sprintf("Humidity: %d%% | Wind: %.1f %s", w.Humidity, w.WindSpeed, windUnit)
	if w.HasUVI {
		meta += fmt.Sprintf(" | UV Index: %.1f", w.UVI)
	}
	if w.MoonLabel != "" {
		if noEmoji || w.MoonEmoji == "" {
			meta += fmt.Sprintf(" | %s", w.MoonLabel)
		} else {
			meta += fmt.Sprintf(" | %s %s", w.MoonEmoji, w.MoonLabel)
		}
	}
	_, err := fmt.Fprintln(out, meta)
	return err
}

func printForecast(out io.Writer, days []DailyForecast, metric, noEmoji bool) error {
	if len(days) == 0 {
		return nil
	}

	tempUnit := "F"
	if metric {
		tempUnit = "C"
	}

	hasPop := days[0].HasPop
	tw := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	if hasPop {
		if _, err := fmt.Fprintln(tw, "\nDate\tCondition\tLow / High\tPrecip"); err != nil {
			return err
		}
	} else {
		if _, err := fmt.Fprintln(tw, "\nDate\tCondition\tLow / High"); err != nil {
			return err
		}
	}

	for _, day := range days {
		dateStr := day.Date.Format("Mon, Jan 02")
		cond := formatCondition(day.Icon, day.Status, noEmoji)
		temps := fmt.Sprintf("%.0f°%s / %.0f°%s", day.MinTemp, tempUnit, day.MaxTemp, tempUnit)
		if hasPop {
			popStr := ""
			if day.Pop > 0 {
				popStr = fmt.Sprintf("%.0f%%", day.Pop)
			}
			if _, err := fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", dateStr, cond, temps, popStr); err != nil {
				return err
			}
		} else {
			if _, err := fmt.Fprintf(tw, "%s\t%s\t%s\n", dateStr, cond, temps); err != nil {
				return err
			}
		}
	}

	return tw.Flush()
}

func newRootCmd() *cobra.Command {
	var metric bool
	var apiKeyFlag string
	var noEmoji bool
	var details bool
	var forecast bool
	var oneCall bool

	cmd := &cobra.Command{
		Use:           "gweather [city]",
		Short:         "Get the current weather for a specified city",
		Args:          cobra.ArbitraryArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			city := strings.TrimSpace(strings.Join(args, " "))
			if city == "" {
				city = strings.TrimSpace(os.Getenv("GWEATHER_DEFAULT_CITY"))
				if city == "" {
					return fmt.Errorf("missing city argument (or set GWEATHER_DEFAULT_CITY)")
				}
			}

			apiKey := apiKeyFlag
			if apiKey == "" {
				apiKey = os.Getenv("OPENWEATHER_API_KEY")
				if apiKey == "" {
					return fmt.Errorf("missing API key")
				}
			}

			units := "imperial"
			if metric {
				units = "metric"
			}

			out := cmd.OutOrStdout()

			if oneCall {
				current, days, err := getOneCallWeather(apiKey, city, units)
				if err != nil {
					return err
				}
				if err := printDetails(out, current, metric, noEmoji); err != nil {
					return err
				}
				return printForecast(out, days, metric, noEmoji)
			}

			current, err := getCurrentWeather(apiKey, city, units)
			if err != nil {
				return err
			}

			if details || forecast {
				if err := printDetails(out, current, metric, noEmoji); err != nil {
					return err
				}
			} else {
				unit := "F"
				if metric {
					unit = "C"
				}
				cond := formatCondition(current.Icon, current.Status, noEmoji)
				if _, err := fmt.Fprintf(out, "%.1f°%s [ %s ]\n", current.Temp, unit, cond); err != nil {
					return err
				}
			}

			if forecast {
				days, err := getForecast(apiKey, city, units)
				if err != nil {
					return err
				}
				return printForecast(out, days, metric, noEmoji)
			}

			return nil
		},
	}

	cmd.Flags().BoolVarP(&metric, "metric", "m", false, "Use metric units (default is imperial)")
	cmd.Flags().StringVarP(&apiKeyFlag, "api-key", "k", "", "OpenWeather API key")
	cmd.Flags().BoolVarP(&noEmoji, "no-emoji", "n", false, "Disable emoji icons in output")
	cmd.Flags().BoolVarP(&details, "details", "d", false, "Show detailed current conditions (feels like, humidity, wind)")
	cmd.Flags().BoolVarP(&forecast, "forecast", "f", false, "Show 5-day forecast (free OpenWeather 2.5 API)")
	cmd.Flags().BoolVarP(&oneCall, "onecall", "o", false, "Use One Call API 3.0 for UV index, moon phase, and 8-day forecast")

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
