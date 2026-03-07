package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDisplayRouteRejectsNoToken(t *testing.T) {
	handler := newMux("test-secret-token", nil, nil, time.Local)
	req := httptest.NewRequest("GET", "/display/wrong-token", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestDisplayRouteAcceptsValidToken(t *testing.T) {
	handler := newMux("test-secret-token", nil, nil, time.Local)
	req := httptest.NewRequest("GET", "/display/test-secret-token", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestDisplayRouteSetsSecurityHeaders(t *testing.T) {
	handler := newMux("test-secret-token", nil, nil, time.Local)
	req := httptest.NewRequest("GET", "/display/test-secret-token", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Header().Get("X-Robots-Tag") != "noindex, nofollow" {
		t.Errorf("expected noindex header, got %q", w.Header().Get("X-Robots-Tag"))
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("expected no-store header, got %q", w.Header().Get("Cache-Control"))
	}
}

func TestDisplayRouteRendersHTML(t *testing.T) {
	// Use today's date so the event falls within the 7-day render window
	today := time.Now().Format("2006-01-02")
	fetcher := &mockFetcher{
		events: []CalendarEvent{
			{Summary: "Test Event", Start: today + "T14:00:00", End: today + "T15:00:00"},
		},
	}
	handler := newMux("test-token", fetcher, nil, time.Local)
	req := httptest.NewRequest("GET", "/display/test-token", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	body := w.Body.String()
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(body, "Test Event") {
		t.Error("expected 'Test Event' in rendered HTML")
	}
	if !strings.Contains(body, "Daylight") {
		t.Error("expected 'Daylight' in page title")
	}
}

func TestDisplayRouteRendersWeather(t *testing.T) {
	weather := &mockWeatherFetcher{
		data: &WeatherData{
			Current: CurrentWeather{
				TempF:     72,
				Condition: "Sunny",
			},
			HourlyForecast: []HourlyWeather{
				{Hour: "12p", TempF: 74, Condition: "Sunny"},
				{Hour: "1p", TempF: 76, Condition: "Partly Cloudy"},
			},
		},
	}
	handler := newMux("test-token", nil, weather, time.Local)
	req := httptest.NewRequest("GET", "/display/test-token", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	body := w.Body.String()
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(body, "72") {
		t.Error("expected current temperature '72' in rendered HTML")
	}
	if !strings.Contains(body, "Sunny") {
		t.Error("expected condition 'Sunny' in rendered HTML")
	}
	if !strings.Contains(body, "Partly Cloudy") {
		t.Error("expected forecast condition 'Partly Cloudy' in rendered HTML")
	}
}

func TestDisplayRouteLandscapeQueryParam(t *testing.T) {
	today := time.Now().Format("2006-01-02")
	fetcher := &mockFetcher{
		events: []CalendarEvent{
			{Summary: "Test Event", Start: today + "T14:00:00", End: today + "T15:00:00"},
		},
	}
	handler := newMux("test-token", fetcher, nil, time.Local)
	req := httptest.NewRequest("GET", "/display/test-token?orientation=landscape", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	body := w.Body.String()
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(body, `class="landscape"`) {
		t.Error("expected class=\"landscape\" on body when ?orientation=landscape")
	}
}

type mockFetcher struct {
	events []CalendarEvent
}

func (m *mockFetcher) FetchEvents() ([]CalendarEvent, error) {
	return m.events, nil
}

