package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// Package-level URLs so they can be overridden in tests.
var (
	baseURL     = "https://api.openweathermap.org/data/2.5/weather"
	forecastURL = "https://api.openweathermap.org/data/2.5/forecast"
	geoURL      = "https://api.openweathermap.org/geo/1.0/direct"
	oneCallURL  = "https://api.openweathermap.org/data/3.0/onecall"
)

// httpClient allows setting a timeout and is overridable in tests.
var httpClient = &http.Client{Timeout: 10 * time.Second}

type apiStatusError struct {
	Code   int
	Status string
}

func (e *apiStatusError) Error() string {
	return fmt.Sprintf("api error: %s", e.Status)
}

type WeatherData struct {
	Name string `json:"name"`
	Main struct {
		Temp      float64 `json:"temp"`
		FeelsLike float64 `json:"feels_like"`
		Humidity  int     `json:"humidity"`
	} `json:"main"`
	Wind struct {
		Speed float64 `json:"speed"`
	} `json:"wind"`
	Weather []struct {
		Description string `json:"description"`
		ID          int    `json:"id"`
		Icon        string `json:"icon"`
	} `json:"weather"`
}

type forecastAPIResponse struct {
	List []struct {
		DtTxt string `json:"dt_txt"`
		Main  struct {
			Temp float64 `json:"temp"`
		} `json:"main"`
		Weather []struct {
			Description string `json:"description"`
			ID          int    `json:"id"`
			Icon        string `json:"icon"`
		} `json:"weather"`
	} `json:"list"`
}

type geoLocation struct {
	Name    string  `json:"name"`
	State   string  `json:"state"`
	Country string  `json:"country"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
}

type oneCallAPIResponse struct {
	Current struct {
		Temp      float64 `json:"temp"`
		FeelsLike float64 `json:"feels_like"`
		Humidity  int     `json:"humidity"`
		WindSpeed float64 `json:"wind_speed"`
		UVI       float64 `json:"uvi"`
		Weather   []struct {
			Description string `json:"description"`
			ID          int    `json:"id"`
			Icon        string `json:"icon"`
		} `json:"weather"`
	} `json:"current"`
	Daily []struct {
		Dt        int64   `json:"dt"`
		MoonPhase float64 `json:"moon_phase"`
		Pop       float64 `json:"pop"`
		Temp      struct {
			Min float64 `json:"min"`
			Max float64 `json:"max"`
		} `json:"temp"`
		Weather []struct {
			Description string `json:"description"`
			ID          int    `json:"id"`
			Icon        string `json:"icon"`
		} `json:"weather"`
	} `json:"daily"`
}

// CurrentWeather holds normalized current weather conditions.
type CurrentWeather struct {
	City      string
	Temp      float64
	FeelsLike float64
	Humidity  int
	WindSpeed float64
	Status    string
	Icon      string
	UVI       float64
	HasUVI    bool
	MoonEmoji string
	MoonLabel string
}

// DailyForecast holds a single day's forecast summary.
type DailyForecast struct {
	Date    time.Time
	MinTemp float64
	MaxTemp float64
	Status  string
	Icon    string
	Pop     float64
	HasPop  bool
}

// getWeatherIconByCode maps OpenWeatherMap icon codes (day/night aware) to emojis.
func getWeatherIconByCode(iconCode string) string {
	switch iconCode {
	case "01d":
		return "☀️"
	case "01n":
		return "🌙"
	case "02d":
		return "🌤️"
	case "02n", "03d", "03n", "04d", "04n":
		return "☁️"
	case "09d", "09n", "10n":
		return "🌧️"
	case "10d":
		return "🌦️"
	case "11d", "11n":
		return "⛈️"
	case "13d", "13n":
		return "❄️"
	case "50d", "50n":
		return "🌫️"
	default:
		return ""
	}
}

// getWeatherIcon returns an emoji representing the weather condition for a given OpenWeatherMap weather code.
func getWeatherIcon(code int) string {
	switch {
	case code >= 200 && code < 300:
		return "⛈️" // Thunderstorm
	case code >= 300 && code < 400:
		return "💧" // Drizzle
	case code >= 500 && code < 600:
		return "🌧️" // Rain
	case code >= 600 && code < 700:
		return "❄️" // Snow
	case code >= 700 && code < 800:
		return "🌫️" // Atmosphere
	case code == 800:
		return "☀️" // Clear
	case code > 800 && code < 900:
		return "☁️" // Clouds
	default:
		return ""
	}
}

func resolveWeatherIcon(iconCode string, id int) string {
	if icon := getWeatherIconByCode(iconCode); icon != "" {
		return icon
	}
	return getWeatherIcon(id)
}

// moonPhaseEmoji converts an OpenWeather moon_phase fraction [0, 1] into an emoji and label.
func moonPhaseEmoji(fraction float64) (string, string) {
	f := math.Mod(fraction, 1.0)
	if f < 0 {
		f += 1.0
	}
	angle := math.Mod(f*360.0, 360.0)

	switch {
	case angle < 10.0 || angle >= 350.0:
		return "🌑", "New Moon"
	case angle < 80.0:
		return "🌒", "Waxing Crescent"
	case angle < 100.0:
		return "🌓", "First Quarter"
	case angle < 170.0:
		return "🌔", "Waxing Gibbous"
	case angle < 190.0:
		return "🌕", "Full Moon"
	case angle < 260.0:
		return "🌖", "Waning Gibbous"
	case angle < 280.0:
		return "🌗", "Last Quarter"
	default:
		return "🌘", "Waning Crescent"
	}
}

func fetchJSON(rawURL string, params url.Values, dst any) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid base URL: %w", err)
	}
	q := u.Query()
	for k, vals := range params {
		for _, v := range vals {
			q.Set(k, v)
		}
	}
	u.RawQuery = q.Encode()

	resp, err := httpClient.Get(u.String())
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			return fmt.Errorf("failed to fetch weather: %w", urlErr.Err)
		}
		return fmt.Errorf("failed to fetch weather: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return &apiStatusError{Code: resp.StatusCode, Status: resp.Status}
	}

	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		return fmt.Errorf("invalid response: %w", err)
	}
	return nil
}

// getCurrentWeather retrieves current weather details using the free 2.5 API.
var getCurrentWeather = func(apiKey, city, units string) (CurrentWeather, error) {
	params := url.Values{
		"q":     {city},
		"appid": {apiKey},
		"units": {units},
	}

	var data WeatherData
	if err := fetchJSON(baseURL, params, &data); err != nil {
		return CurrentWeather{}, err
	}

	status := ""
	icon := ""
	if len(data.Weather) > 0 {
		status = data.Weather[0].Description
		icon = resolveWeatherIcon(data.Weather[0].Icon, data.Weather[0].ID)
	}

	name := data.Name
	if name == "" {
		name = city
	}

	return CurrentWeather{
		City:      name,
		Temp:      data.Main.Temp,
		FeelsLike: data.Main.FeelsLike,
		Humidity:  data.Main.Humidity,
		WindSpeed: data.Wind.Speed,
		Status:    status,
		Icon:      icon,
	}, nil
}

// getWeather retrieves the temperature, description, and icon for a city.
var getWeather = func(apiKey, city, units string) (float64, string, string, error) {
	w, err := getCurrentWeather(apiKey, city, units)
	if err != nil {
		return 0, "", "", err
	}
	return w.Temp, w.Status, w.Icon, nil
}

// getForecast retrieves a 5-day daily summary using the free 2.5 forecast API.
var getForecast = func(apiKey, city, units string) ([]DailyForecast, error) {
	params := url.Values{
		"q":     {city},
		"appid": {apiKey},
		"units": {units},
	}

	var data forecastAPIResponse
	if err := fetchJSON(forecastURL, params, &data); err != nil {
		return nil, err
	}

	type rawItem struct {
		dtTxt string
		temp  float64
		desc  string
		icon  string
	}
	groups := make(map[string][]rawItem)
	for _, item := range data.List {
		parts := strings.SplitN(item.DtTxt, " ", 2)
		if len(parts) == 0 || parts[0] == "" {
			continue
		}
		dateStr := parts[0]
		desc := ""
		icon := ""
		if len(item.Weather) > 0 {
			desc = item.Weather[0].Description
			icon = resolveWeatherIcon(item.Weather[0].Icon, item.Weather[0].ID)
		}
		groups[dateStr] = append(groups[dateStr], rawItem{
			dtTxt: item.DtTxt,
			temp:  item.Main.Temp,
			desc:  desc,
			icon:  icon,
		})
	}

	dates := make([]string, 0, len(groups))
	for d := range groups {
		dates = append(dates, d)
	}
	sort.Strings(dates)

	result := make([]DailyForecast, 0, len(dates))
	for _, dateStr := range dates {
		items := groups[dateStr]
		minTemp := items[0].temp
		maxTemp := items[0].temp
		rep := items[len(items)/2]
		for _, it := range items {
			if it.temp < minTemp {
				minTemp = it.temp
			}
			if it.temp > maxTemp {
				maxTemp = it.temp
			}
			if strings.Contains(it.dtTxt, "12:00:00") {
				rep = it
			}
		}
		dateObj, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			continue
		}
		result = append(result, DailyForecast{
			Date:    dateObj,
			MinTemp: minTemp,
			MaxTemp: maxTemp,
			Status:  rep.desc,
			Icon:    rep.icon,
		})
	}

	return result, nil
}

// getOneCallWeather resolves coordinates via Geocoding 1.0 and fetches One Call API 3.0 data.
var getOneCallWeather = func(apiKey, city, units string) (CurrentWeather, []DailyForecast, error) {
	geoParams := url.Values{
		"q":     {city},
		"limit": {"1"},
		"appid": {apiKey},
	}

	var locations []geoLocation
	if err := fetchJSON(geoURL, geoParams, &locations); err != nil {
		return CurrentWeather{}, nil, err
	}
	if len(locations) == 0 {
		return CurrentWeather{}, nil, fmt.Errorf("could not find location %q", city)
	}

	loc := locations[0]
	displayName := loc.Name
	if loc.State != "" {
		displayName += ", " + loc.State
	}
	if loc.Country != "" {
		displayName += ", " + loc.Country
	}

	oneCallParams := url.Values{
		"lat":     {fmt.Sprintf("%f", loc.Lat)},
		"lon":     {fmt.Sprintf("%f", loc.Lon)},
		"exclude": {"minutely,hourly,alerts"},
		"appid":   {apiKey},
		"units":   {units},
	}

	var data oneCallAPIResponse
	if err := fetchJSON(oneCallURL, oneCallParams, &data); err != nil {
		var statusErr *apiStatusError
		if errors.As(err, &statusErr) && statusErr.Code == http.StatusUnauthorized {
			return CurrentWeather{}, nil, fmt.Errorf("unauthorized for One Call API 3.0 (requires an active One Call by Call 3.0 subscription)")
		}
		return CurrentWeather{}, nil, err
	}

	status := ""
	icon := ""
	if len(data.Current.Weather) > 0 {
		status = data.Current.Weather[0].Description
		icon = resolveWeatherIcon(data.Current.Weather[0].Icon, data.Current.Weather[0].ID)
	}

	current := CurrentWeather{
		City:      displayName,
		Temp:      data.Current.Temp,
		FeelsLike: data.Current.FeelsLike,
		Humidity:  data.Current.Humidity,
		WindSpeed: data.Current.WindSpeed,
		Status:    status,
		Icon:      icon,
		UVI:       data.Current.UVI,
		HasUVI:    true,
	}

	if len(data.Daily) > 0 {
		current.MoonEmoji, current.MoonLabel = moonPhaseEmoji(data.Daily[0].MoonPhase)
	}

	daily := make([]DailyForecast, 0, len(data.Daily))
	for _, d := range data.Daily {
		dStatus := ""
		dIcon := ""
		if len(d.Weather) > 0 {
			dStatus = d.Weather[0].Description
			dIcon = resolveWeatherIcon(d.Weather[0].Icon, d.Weather[0].ID)
		}
		daily = append(daily, DailyForecast{
			Date:    time.Unix(d.Dt, 0),
			MinTemp: d.Temp.Min,
			MaxTemp: d.Temp.Max,
			Status:  dStatus,
			Icon:    dIcon,
			Pop:     d.Pop * 100,
			HasPop:  true,
		})
	}

	return current, daily, nil
}
