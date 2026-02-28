package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"sync"
	"time"
)

type WeatherData struct {
	Current        CurrentWeather
	HourlyForecast []HourlyWeather
}

type CurrentWeather struct {
	TempF     int    // temperature in Fahrenheit
	Condition string // e.g. "Sunny", "Cloudy", "Rain"
}

type HourlyWeather struct {
	Hour      string // e.g. "11a", "12p", "1p"
	TempF     int
	Condition string
}

type weatherFetcher interface {
	FetchWeather() (*WeatherData, error)
}

type openMeteoFetcher struct {
	lat      float64
	lon      float64
	location *time.Location
}

func (f *openMeteoFetcher) FetchWeather() (*WeatherData, error) {
	url := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%f&longitude=%f&current=temperature_2m,weather_code&hourly=temperature_2m,weather_code&temperature_unit=fahrenheit&timezone=auto&forecast_days=1",
		f.lat, f.lon,
	)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetching weather: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("weather API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading weather response: %w", err)
	}

	now := time.Now().In(f.location)
	return parseOpenMeteoResponse(body, now)
}

// openMeteoResponse represents the JSON structure from the Open-Meteo API.
type openMeteoResponse struct {
	Current struct {
		Temperature2m float64 `json:"temperature_2m"`
		WeatherCode   int     `json:"weather_code"`
	} `json:"current"`
	Hourly struct {
		Time          []string  `json:"time"`
		Temperature2m []float64 `json:"temperature_2m"`
		WeatherCode   []int     `json:"weather_code"`
	} `json:"hourly"`
}

func parseOpenMeteoResponse(body []byte, now time.Time) (*WeatherData, error) {
	var resp openMeteoResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parsing weather JSON: %w", err)
	}

	data := &WeatherData{
		Current: CurrentWeather{
			TempF:     int(math.Round(resp.Current.Temperature2m)),
			Condition: weatherCodeToCondition(resp.Current.WeatherCode),
		},
	}

	currentHour := now.Hour()

	for i, timeStr := range resp.Hourly.Time {
		if i >= len(resp.Hourly.Temperature2m) || i >= len(resp.Hourly.WeatherCode) {
			break
		}

		t, err := time.Parse("2006-01-02T15:04", timeStr)
		if err != nil {
			continue
		}

		hour := t.Hour()
		if hour < currentHour {
			continue
		}

		data.HourlyForecast = append(data.HourlyForecast, HourlyWeather{
			Hour:      formatHourCompact(hour),
			TempF:     int(math.Round(resp.Hourly.Temperature2m[i])),
			Condition: weatherCodeToCondition(resp.Hourly.WeatherCode[i]),
		})
	}

	return data, nil
}

// formatHourCompact formats a 24-hour value as compact AM/PM, e.g. "11a", "12p", "1p".
func formatHourCompact(hour int) string {
	switch {
	case hour == 0:
		return "12a"
	case hour < 12:
		return fmt.Sprintf("%da", hour)
	case hour == 12:
		return "12p"
	default:
		return fmt.Sprintf("%dp", hour-12)
	}
}

func weatherCodeToCondition(code int) string {
	switch code {
	case 0:
		return "Clear"
	case 1:
		return "Mostly Clear"
	case 2:
		return "Partly Cloudy"
	case 3:
		return "Cloudy"
	case 45, 48:
		return "Fog"
	case 51, 53, 55:
		return "Drizzle"
	case 61, 63, 65:
		return "Rain"
	case 66, 67:
		return "Freezing Rain"
	case 71, 73, 75:
		return "Snow"
	case 77:
		return "Snow Grains"
	case 80, 81, 82:
		return "Showers"
	case 85, 86:
		return "Snow Showers"
	case 95:
		return "Thunderstorm"
	case 96, 99:
		return "Thunderstorm + Hail"
	default:
		return "Unknown"
	}
}

// Cache wrapper to avoid hitting Open-Meteo API on every page refresh
type cachedWeatherFetcher struct {
	mu        sync.Mutex
	inner     weatherFetcher
	data      *WeatherData
	lastFetch time.Time
	cacheTTL  time.Duration
}

func newCachedWeatherFetcher(inner weatherFetcher, ttl time.Duration) *cachedWeatherFetcher {
	return &cachedWeatherFetcher{
		inner:    inner,
		cacheTTL: ttl,
	}
}

func (c *cachedWeatherFetcher) FetchWeather() (*WeatherData, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if time.Since(c.lastFetch) < c.cacheTTL && c.data != nil {
		return c.data, nil
	}

	data, err := c.inner.FetchWeather()
	if err != nil {
		// Return stale cache on error
		if c.data != nil {
			log.Printf("weather fetch error (serving stale): %v", err)
			return c.data, nil
		}
		return nil, err
	}

	c.data = data
	c.lastFetch = time.Now()
	return data, nil
}
