package main

import (
	"errors"
	"testing"
	"time"
)

func TestWeatherCodeToCondition(t *testing.T) {
	tests := []struct {
		code     int
		expected string
	}{
		{0, "Clear"},
		{1, "Mostly Clear"},
		{2, "Partly Cloudy"},
		{3, "Cloudy"},
		{45, "Fog"},
		{48, "Fog"},
		{51, "Drizzle"},
		{53, "Drizzle"},
		{55, "Drizzle"},
		{61, "Rain"},
		{63, "Rain"},
		{65, "Rain"},
		{66, "Freezing Rain"},
		{67, "Freezing Rain"},
		{71, "Snow"},
		{73, "Snow"},
		{75, "Snow"},
		{77, "Snow Grains"},
		{80, "Showers"},
		{81, "Showers"},
		{82, "Showers"},
		{85, "Snow Showers"},
		{86, "Snow Showers"},
		{95, "Thunderstorm"},
		{96, "Thunderstorm + Hail"},
		{99, "Thunderstorm + Hail"},
		{999, "Unknown"},
	}

	for _, tt := range tests {
		got := weatherCodeToCondition(tt.code)
		if got != tt.expected {
			t.Errorf("weatherCodeToCondition(%d) = %q, want %q", tt.code, got, tt.expected)
		}
	}
}

func TestParseOpenMeteoResponse(t *testing.T) {
	// Simulate "now" as 2026-02-21 at 14:30 (2:30 PM) in UTC
	now := time.Date(2026, 2, 21, 14, 30, 0, 0, time.UTC)

	sampleJSON := []byte(`{
		"current": {
			"temperature_2m": 62.3,
			"weather_code": 2
		},
		"hourly": {
			"time": [
				"2026-02-21T00:00", "2026-02-21T01:00", "2026-02-21T02:00",
				"2026-02-21T03:00", "2026-02-21T04:00", "2026-02-21T05:00",
				"2026-02-21T06:00", "2026-02-21T07:00", "2026-02-21T08:00",
				"2026-02-21T09:00", "2026-02-21T10:00", "2026-02-21T11:00",
				"2026-02-21T12:00", "2026-02-21T13:00", "2026-02-21T14:00",
				"2026-02-21T15:00", "2026-02-21T16:00", "2026-02-21T17:00",
				"2026-02-21T18:00", "2026-02-21T19:00", "2026-02-21T20:00",
				"2026-02-21T21:00", "2026-02-21T22:00", "2026-02-21T23:00"
			],
			"temperature_2m": [
				55.1, 54.2, 53.8, 52.9, 52.1, 51.5,
				52.0, 54.3, 57.1, 59.8, 61.5, 63.2,
				64.8, 65.1, 64.5, 63.0, 61.2, 58.9,
				56.5, 55.0, 54.1, 53.2, 52.5, 51.8
			],
			"weather_code": [
				0, 0, 0, 0, 1, 1,
				1, 2, 2, 2, 3, 3,
				61, 61, 2, 1, 0, 0,
				0, 0, 0, 0, 0, 0
			]
		}
	}`)

	data, err := parseOpenMeteoResponse(sampleJSON, now)
	if err != nil {
		t.Fatalf("parseOpenMeteoResponse returned error: %v", err)
	}

	// Verify current weather
	if data.Current.TempF != 62 {
		t.Errorf("current temp: got %d, want 62", data.Current.TempF)
	}
	if data.Current.Condition != "Partly Cloudy" {
		t.Errorf("current condition: got %q, want %q", data.Current.Condition, "Partly Cloudy")
	}

	// At 14:30, Morning (6-11) is fully past.
	// Expect 2 period summaries: Aftn (hours 14-16) and Eve (hours 17-21)
	if len(data.HourlyForecast) != 2 {
		t.Fatalf("hourly forecast count: got %d, want 2", len(data.HourlyForecast))
	}

	// Afternoon: hours 14-16, temps [64.5, 63.0, 61.2], codes [2, 1, 0]
	// High temp = 65 (round(64.5)), worst code = 2 (Partly Cloudy)
	if data.HourlyForecast[0].Hour != "Aftn" {
		t.Errorf("first period: got %q, want %q", data.HourlyForecast[0].Hour, "Aftn")
	}
	if data.HourlyForecast[0].TempF != 65 {
		t.Errorf("afternoon high temp: got %d, want 65", data.HourlyForecast[0].TempF)
	}
	if data.HourlyForecast[0].Condition != "Partly Cloudy" {
		t.Errorf("afternoon condition: got %q, want %q", data.HourlyForecast[0].Condition, "Partly Cloudy")
	}

	// Evening: hours 17-21, temps [58.9, 56.5, 55.0, 54.1, 53.2], codes [0, 0, 0, 0, 0]
	// High temp = 59 (round(58.9)), worst code = 0 (Clear)
	if data.HourlyForecast[1].Hour != "Eve" {
		t.Errorf("second period: got %q, want %q", data.HourlyForecast[1].Hour, "Eve")
	}
	if data.HourlyForecast[1].TempF != 59 {
		t.Errorf("evening high temp: got %d, want 59", data.HourlyForecast[1].TempF)
	}
	if data.HourlyForecast[1].Condition != "Clear" {
		t.Errorf("evening condition: got %q, want %q", data.HourlyForecast[1].Condition, "Clear")
	}
}

func TestSummarizePeriods(t *testing.T) {
	t.Run("all periods available early morning", func(t *testing.T) {
		// At 6am, all three periods should be present
		hourlyTimes := []string{
			"2026-02-21T06:00", "2026-02-21T07:00", "2026-02-21T08:00",
			"2026-02-21T09:00", "2026-02-21T10:00", "2026-02-21T11:00",
			"2026-02-21T12:00", "2026-02-21T13:00", "2026-02-21T14:00",
			"2026-02-21T15:00", "2026-02-21T16:00",
			"2026-02-21T17:00", "2026-02-21T18:00", "2026-02-21T19:00",
			"2026-02-21T20:00", "2026-02-21T21:00",
		}
		temps := []float64{
			52.0, 54.3, 57.1, 59.8, 61.5, 63.2, // morning: high=63.2
			64.8, 65.1, 64.5, 63.0, 61.2, // afternoon: high=65.1
			58.9, 56.5, 55.0, 54.1, 53.2, // evening: high=58.9
		}
		codes := []int{
			1, 2, 2, 2, 3, 3, // morning: worst=3 (Cloudy)
			61, 61, 2, 1, 0, // afternoon: worst=61 (Rain)
			0, 0, 0, 0, 0, // evening: worst=0 (Clear)
		}

		result := summarizePeriods(hourlyTimes, temps, codes, 6)
		if len(result) != 3 {
			t.Fatalf("expected 3 periods, got %d", len(result))
		}

		// Morning
		if result[0].Hour != "Morn" {
			t.Errorf("first period: got %q, want %q", result[0].Hour, "Morn")
		}
		if result[0].TempF != 63 {
			t.Errorf("morning high temp: got %d, want 63", result[0].TempF)
		}
		if result[0].Condition != "Cloudy" {
			t.Errorf("morning condition: got %q, want %q", result[0].Condition, "Cloudy")
		}

		// Afternoon
		if result[1].Hour != "Aftn" {
			t.Errorf("second period: got %q, want %q", result[1].Hour, "Aftn")
		}
		if result[1].TempF != 65 {
			t.Errorf("afternoon high temp: got %d, want 65", result[1].TempF)
		}
		if result[1].Condition != "Rain" {
			t.Errorf("afternoon condition: got %q, want %q", result[1].Condition, "Rain")
		}

		// Evening
		if result[2].Hour != "Eve" {
			t.Errorf("third period: got %q, want %q", result[2].Hour, "Eve")
		}
		if result[2].TempF != 59 {
			t.Errorf("evening high temp: got %d, want 59", result[2].TempF)
		}
		if result[2].Condition != "Clear" {
			t.Errorf("evening condition: got %q, want %q", result[2].Condition, "Clear")
		}
	})

	t.Run("morning past skipped", func(t *testing.T) {
		// At 14:00, morning is fully past — only Aftn and Eve
		hourlyTimes := []string{
			"2026-02-21T06:00", "2026-02-21T07:00", "2026-02-21T08:00",
			"2026-02-21T09:00", "2026-02-21T10:00", "2026-02-21T11:00",
			"2026-02-21T12:00", "2026-02-21T13:00", "2026-02-21T14:00",
			"2026-02-21T15:00", "2026-02-21T16:00",
			"2026-02-21T17:00", "2026-02-21T18:00", "2026-02-21T19:00",
			"2026-02-21T20:00", "2026-02-21T21:00",
		}
		temps := []float64{
			52.0, 54.3, 57.1, 59.8, 61.5, 63.2,
			64.8, 65.1, 64.5, 63.0, 61.2,
			58.9, 56.5, 55.0, 54.1, 53.2,
		}
		codes := []int{
			1, 2, 2, 2, 3, 3,
			61, 61, 2, 1, 0,
			0, 0, 0, 0, 0,
		}

		result := summarizePeriods(hourlyTimes, temps, codes, 14)
		if len(result) != 2 {
			t.Fatalf("expected 2 periods, got %d", len(result))
		}
		if result[0].Hour != "Aftn" {
			t.Errorf("first period: got %q, want %q", result[0].Hour, "Aftn")
		}
		if result[1].Hour != "Eve" {
			t.Errorf("second period: got %q, want %q", result[1].Hour, "Eve")
		}
	})

	t.Run("evening only", func(t *testing.T) {
		// At 19:00, only evening hours 19-21 remain
		hourlyTimes := []string{
			"2026-02-21T17:00", "2026-02-21T18:00", "2026-02-21T19:00",
			"2026-02-21T20:00", "2026-02-21T21:00",
		}
		temps := []float64{58.9, 56.5, 55.0, 54.1, 53.2}
		codes := []int{0, 0, 2, 0, 0}

		result := summarizePeriods(hourlyTimes, temps, codes, 19)
		if len(result) != 1 {
			t.Fatalf("expected 1 period, got %d", len(result))
		}
		if result[0].Hour != "Eve" {
			t.Errorf("period: got %q, want %q", result[0].Hour, "Eve")
		}
		if result[0].TempF != 55 {
			t.Errorf("evening high temp: got %d, want 55", result[0].TempF)
		}
		if result[0].Condition != "Partly Cloudy" {
			t.Errorf("evening condition: got %q, want %q", result[0].Condition, "Partly Cloudy")
		}
	})

	t.Run("past all periods", func(t *testing.T) {
		// At 22:00, all periods are past
		hourlyTimes := []string{
			"2026-02-21T22:00", "2026-02-21T23:00",
		}
		temps := []float64{50.0, 49.0}
		codes := []int{0, 0}

		result := summarizePeriods(hourlyTimes, temps, codes, 22)
		if len(result) != 0 {
			t.Fatalf("expected 0 periods, got %d", len(result))
		}
	})

	t.Run("empty data", func(t *testing.T) {
		result := summarizePeriods(nil, nil, nil, 10)
		if len(result) != 0 {
			t.Fatalf("expected 0 periods, got %d", len(result))
		}
	})
}

func TestParseOpenMeteoResponseInvalidJSON(t *testing.T) {
	now := time.Date(2026, 2, 21, 14, 0, 0, 0, time.UTC)
	_, err := parseOpenMeteoResponse([]byte(`{invalid`), now)
	if err == nil {
		t.Error("expected error for invalid JSON, got nil")
	}
}

func TestCachedWeatherFetcher(t *testing.T) {
	mock := &mockWeatherFetcher{
		data: &WeatherData{
			Current: CurrentWeather{TempF: 70, Condition: "Clear"},
		},
	}

	cached := newCachedWeatherFetcher(mock, 5*time.Minute)

	// First call should hit the inner fetcher
	data1, err := cached.FetchWeather()
	if err != nil {
		t.Fatalf("first fetch: %v", err)
	}
	if data1.Current.TempF != 70 {
		t.Errorf("first fetch temp: got %d, want 70", data1.Current.TempF)
	}
	if mock.callCount != 1 {
		t.Errorf("expected 1 call to inner, got %d", mock.callCount)
	}

	// Second call should return cached data (inner not called again)
	data2, err := cached.FetchWeather()
	if err != nil {
		t.Fatalf("second fetch: %v", err)
	}
	if data2.Current.TempF != 70 {
		t.Errorf("second fetch temp: got %d, want 70", data2.Current.TempF)
	}
	if mock.callCount != 1 {
		t.Errorf("expected still 1 call to inner, got %d", mock.callCount)
	}

	// Simulate error from inner fetcher — should return stale cache
	mock.err = errors.New("network error")
	// Force cache expiry by manipulating lastFetch
	cached.mu.Lock()
	cached.lastFetch = time.Now().Add(-10 * time.Minute)
	cached.mu.Unlock()

	data3, err := cached.FetchWeather()
	if err != nil {
		t.Fatalf("stale fetch should not error: %v", err)
	}
	if data3.Current.TempF != 70 {
		t.Errorf("stale fetch temp: got %d, want 70", data3.Current.TempF)
	}

	// When no cache exists and inner errors, should return error
	cached2 := newCachedWeatherFetcher(&mockWeatherFetcher{
		err: errors.New("fail"),
	}, 5*time.Minute)
	_, err = cached2.FetchWeather()
	if err == nil {
		t.Error("expected error when no cache and inner fails, got nil")
	}
}

type mockWeatherFetcher struct {
	data      *WeatherData
	err       error
	callCount int
}

func (m *mockWeatherFetcher) FetchWeather() (*WeatherData, error) {
	m.callCount++
	if m.err != nil {
		return nil, m.err
	}
	return m.data, nil
}
