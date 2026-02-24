package main

import (
	"testing"
	"time"

	"google.golang.org/api/calendar/v3"
)

func TestParseEventsResponse(t *testing.T) {
	apiEvents := &calendar.Events{
		Items: []*calendar.Event{
			{
				Summary: "Team Meeting",
				Start:   &calendar.EventDateTime{DateTime: "2026-06-21T10:00:00-07:00"},
				End:     &calendar.EventDateTime{DateTime: "2026-06-21T11:00:00-07:00"},
			},
			{
				Summary: "School Holiday",
				Start:   &calendar.EventDateTime{Date: "2026-06-22"},
				End:     &calendar.EventDateTime{Date: "2026-06-23"},
			},
		},
	}

	events := parseEventsResponse(apiEvents)

	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}

	if events[0].Summary != "Team Meeting" {
		t.Errorf("expected 'Team Meeting', got %q", events[0].Summary)
	}
	if events[0].AllDay {
		t.Error("expected timed event, got all-day")
	}
	if events[0].Start != "2026-06-21T10:00:00-07:00" {
		t.Errorf("expected start '2026-06-21T10:00:00-07:00', got %q", events[0].Start)
	}

	if events[1].Summary != "School Holiday" {
		t.Errorf("expected 'School Holiday', got %q", events[1].Summary)
	}
	if !events[1].AllDay {
		t.Error("expected all-day event")
	}
	if events[1].Start != "2026-06-22" {
		t.Errorf("expected start '2026-06-22', got %q", events[1].Start)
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
