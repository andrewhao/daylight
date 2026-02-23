package main

import (
	"testing"
	"time"
)

func TestGoogleCalendarFetcherParsesEvents(t *testing.T) {
	// Mock Google Calendar API response
	response := map[string]interface{}{
		"items": []map[string]interface{}{
			{
				"summary": "Team Meeting",
				"start":   map[string]string{"dateTime": "2026-06-21T10:00:00-07:00"},
				"end":     map[string]string{"dateTime": "2026-06-21T11:00:00-07:00"},
			},
			{
				"summary": "School Holiday",
				"start":   map[string]string{"date": "2026-06-22"},
				"end":     map[string]string{"date": "2026-06-23"},
			},
		},
	}

	events, err := parseCalendarResponse(response)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}

	if events[0].Summary != "Team Meeting" {
		t.Errorf("expected 'Team Meeting', got %q", events[0].Summary)
	}
	if events[0].AllDay {
		t.Error("expected timed event, got all-day")
	}

	if events[1].Summary != "School Holiday" {
		t.Errorf("expected 'School Holiday', got %q", events[1].Summary)
	}
	if !events[1].AllDay {
		t.Error("expected all-day event")
	}
}

func TestGoogleCalendarFetcherTimeRange(t *testing.T) {
	now := time.Date(2026, 6, 21, 10, 0, 0, 0, time.UTC)
	min, max := calendarTimeRange(now)

	// Min should be start of today
	expectedMin := "2026-06-21T00:00:00Z"
	if min != expectedMin {
		t.Errorf("expected min %s, got %s", expectedMin, min)
	}

	// Max should be end of day 7 days from now
	expectedMax := "2026-06-28T23:59:59Z"
	if max != expectedMax {
		t.Errorf("expected max %s, got %s", expectedMax, max)
	}
}
