package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestRenderDisplay(t *testing.T) {
	now := time.Date(2026, 6, 21, 10, 42, 0, 0, time.Local)
	events := []CalendarEvent{
		{Summary: "Pediatrician", Start: "2026-06-21T09:00:00", End: "2026-06-21T10:00:00"},
		{Summary: "Lunch with Grandma", Start: "2026-06-21T12:30:00", End: "2026-06-21T13:30:00"},
	}

	var buf bytes.Buffer
	err := renderDisplay(&buf, now, events)
	if err != nil {
		t.Fatalf("render error: %v", err)
	}

	html := buf.String()

	// Check time is rendered
	if !strings.Contains(html, "10:42") {
		t.Error("expected time 10:42 in output")
	}

	// Check date is rendered (June 21, 2026 is a Sunday)
	if !strings.Contains(html, "Sun") || !strings.Contains(html, "Jun 21") {
		t.Error("expected date in output")
	}

	// Check events are rendered
	if !strings.Contains(html, "Pediatrician") {
		t.Error("expected event 'Pediatrician' in output")
	}
	if !strings.Contains(html, "Lunch with Grandma") {
		t.Error("expected event 'Lunch with Grandma' in output")
	}

	// Check meta refresh tag
	if !strings.Contains(html, `http-equiv="refresh"`) {
		t.Error("expected meta refresh tag")
	}

	// Check Inter font is loaded
	if !strings.Contains(html, "fonts.googleapis.com") {
		t.Error("expected Google Fonts link for Inter")
	}
}

func TestRenderDisplayGroupsByDay(t *testing.T) {
	now := time.Date(2026, 6, 21, 10, 0, 0, 0, time.Local)
	events := []CalendarEvent{
		{Summary: "Today Event", Start: "2026-06-21T09:00:00", End: "2026-06-21T10:00:00"},
		{Summary: "Tomorrow Event", Start: "2026-06-22T14:00:00", End: "2026-06-22T15:00:00"},
	}

	var buf bytes.Buffer
	err := renderDisplay(&buf, now, events)
	if err != nil {
		t.Fatalf("render error: %v", err)
	}

	html := buf.String()

	if !strings.Contains(html, "TODAY") {
		t.Error("expected 'TODAY' section header")
	}
	if !strings.Contains(html, "TOMORROW") {
		t.Error("expected 'TOMORROW' section header")
	}
}

func TestRenderDisplayAllDayEvents(t *testing.T) {
	now := time.Date(2026, 6, 21, 10, 0, 0, 0, time.Local)
	events := []CalendarEvent{
		{Summary: "School Holiday", Start: "2026-06-21", AllDay: true},
	}

	var buf bytes.Buffer
	err := renderDisplay(&buf, now, events)
	if err != nil {
		t.Fatalf("render error: %v", err)
	}

	html := buf.String()

	if !strings.Contains(html, "School Holiday") {
		t.Error("expected all-day event in output")
	}
}
