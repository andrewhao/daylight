package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDisplayRouteRejectsNoToken(t *testing.T) {
	handler := newMux("test-secret-token", nil, time.Local)
	req := httptest.NewRequest("GET", "/display/wrong-token", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestDisplayRouteAcceptsValidToken(t *testing.T) {
	handler := newMux("test-secret-token", nil, time.Local)
	req := httptest.NewRequest("GET", "/display/test-secret-token", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestDisplayRouteSetsSecurityHeaders(t *testing.T) {
	handler := newMux("test-secret-token", nil, time.Local)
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
	handler := newMux("test-token", fetcher, time.Local)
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

type mockFetcher struct {
	events []CalendarEvent
}

func (m *mockFetcher) FetchEvents() ([]CalendarEvent, error) {
	return m.events, nil
}
