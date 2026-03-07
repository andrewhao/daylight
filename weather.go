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
	data.HourlyForecast = summarizePeriods(resp.Hourly.Time, resp.Hourly.Temperature2m, resp.Hourly.WeatherCode, currentHour)

	return data, nil
}

// summarizePeriods groups hourly weather data into Morning/Afternoon/Evening periods.
// Periods fully in the past (all hours < currentHour) are omitted.
func summarizePeriods(times []string, temps []float64, codes []int, currentHour int) []HourlyWeather {
	type period struct {
		label    string
		startHr  int
		endHr    int // inclusive
		highTemp float64
		maxCode  int
		hasData  bool
	}

	periods := []period{
		{label: "Morn", startHr: 6, endHr: 11},
		{label: "Aftn", startHr: 12, endHr: 16},
		{label: "Eve", startHr: 17, endHr: 21},
	}

	for i, timeStr := range times {
		if i >= len(temps) || i >= len(codes) {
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

		for j := range periods {
			if hour >= periods[j].startHr && hour <= periods[j].endHr {
				if !periods[j].hasData || temps[i] > periods[j].highTemp {
					periods[j].highTemp = temps[i]
				}
				if !periods[j].hasData || codes[i] > periods[j].maxCode {
					periods[j].maxCode = codes[i]
				}
				periods[j].hasData = true
				break
			}
		}
	}

	var result []HourlyWeather
	for _, p := range periods {
		if !p.hasData {
			continue
		}
		result = append(result, HourlyWeather{
			Hour:      p.label,
			TempF:     int(math.Round(p.highTemp)),
			Condition: weatherCodeToCondition(p.maxCode),
		})
	}
	return result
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
