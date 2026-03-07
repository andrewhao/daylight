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
	err := renderDisplay(&buf, now, events, nil, "")
	if err != nil {
		t.Fatalf("render error: %v", err)
	}

	html := buf.String()

	// Check time is rendered in 12-hour format
	if !strings.Contains(html, "10:42am") {
		t.Error("expected time 10:42am in output")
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
	err := renderDisplay(&buf, now, events, nil, "")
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
	// June 23, 2026 is a Tuesday — verify correct weekday, not literal "MON"
	if !strings.Contains(html, "TUE JUN 23") {
		t.Errorf("expected 'TUE JUN 23' for day 2, got something else")
	}
	// Verify no literal "MON JAN" (the Go format bug)
	if strings.Contains(html, "MON JAN") {
		t.Error("found literal 'MON JAN' — day format is broken, should use strings.ToUpper(day.Format(...))")
	}
}

func TestRenderDisplayAllDayEvents(t *testing.T) {
	now := time.Date(2026, 6, 21, 10, 0, 0, 0, time.Local)
	events := []CalendarEvent{
		{Summary: "School Holiday", Start: "2026-06-21", AllDay: true},
	}

	var buf bytes.Buffer
	err := renderDisplay(&buf, now, events, nil, "")
	if err != nil {
		t.Fatalf("render error: %v", err)
	}

	html := buf.String()

	if !strings.Contains(html, "School Holiday") {
		t.Error("expected all-day event in output")
	}
}

func TestRenderDisplayWithWeather(t *testing.T) {
	now := time.Date(2026, 6, 21, 10, 42, 0, 0, time.Local)
	events := []CalendarEvent{
		{Summary: "Pediatrician", Start: "2026-06-21T09:00:00", End: "2026-06-21T10:00:00"},
	}
	weather := &WeatherData{
		Current: CurrentWeather{
			TempF:     62,
			Condition: "Partly Cloudy",
		},
		HourlyForecast: []HourlyWeather{
			{Hour: "Morn", TempF: 64, Condition: "Cloudy"},
			{Hour: "Aftn", TempF: 68, Condition: "Clear"},
			{Hour: "Eve", TempF: 58, Condition: "Clear"},
		},
	}

	var buf bytes.Buffer
	err := renderDisplay(&buf, now, events, weather, "")
	if err != nil {
		t.Fatalf("render error: %v", err)
	}

	html := buf.String()

	// Current temp appears
	if !strings.Contains(html, "62") {
		t.Error("expected current temp 62 in output")
	}

	// Condition appears
	if !strings.Contains(html, "Partly Cloudy") {
		t.Error("expected condition 'Partly Cloudy' in output")
	}

	// Period forecast labels and temps appear
	if !strings.Contains(html, "Morn") {
		t.Error("expected forecast period 'Morn' in output")
	}
	if !strings.Contains(html, "64") {
		t.Error("expected forecast temp 64 in output")
	}
	if !strings.Contains(html, "Aftn") {
		t.Error("expected forecast period 'Aftn' in output")
	}
	if !strings.Contains(html, "68") {
		t.Error("expected forecast temp 68 in output")
	}
	if !strings.Contains(html, "Eve") {
		t.Error("expected forecast period 'Eve' in output")
	}
	if !strings.Contains(html, "58") {
		t.Error("expected forecast temp 58 in output")
	}

	// Weather section should have the weather sidebar class
	if !strings.Contains(html, "weather") {
		t.Error("expected 'weather' CSS class in output")
	}

	// Clock should still render in 12-hour format
	if !strings.Contains(html, "10:42am") {
		t.Error("expected time 10:42am in output")
	}

	// Events should still render
	if !strings.Contains(html, "Pediatrician") {
		t.Error("expected event 'Pediatrician' in output")
	}
}

func TestRenderDisplayWithRFC3339Timestamps(t *testing.T) {
	now := time.Date(2026, 6, 21, 10, 0, 0, 0, time.Local)
	events := []CalendarEvent{
		{Summary: "RFC3339 Event", Start: "2026-06-21T09:00:00-07:00", End: "2026-06-21T10:00:00-07:00"},
		{Summary: "Tomorrow RFC3339", Start: "2026-06-22T14:00:00-07:00", End: "2026-06-22T15:00:00-07:00"},
	}

	var buf bytes.Buffer
	err := renderDisplay(&buf, now, events, nil, "")
	if err != nil {
		t.Fatalf("render error: %v", err)
	}

	html := buf.String()

	if !strings.Contains(html, "RFC3339 Event") {
		t.Error("expected 'RFC3339 Event' in output — timed events with timezone offset are being dropped")
	}
	if !strings.Contains(html, "Tomorrow RFC3339") {
		t.Error("expected 'Tomorrow RFC3339' in output")
	}
}

func TestRenderDisplayConvertsTimezone(t *testing.T) {
	// User is in Pacific (UTC-7), event created in Eastern (UTC-4)
	pacific, _ := time.LoadLocation("America/Los_Angeles")
	now := time.Date(2026, 6, 21, 10, 0, 0, 0, pacific)

	events := []CalendarEvent{
		// 14:00 Eastern = 11:00 Pacific
		{Summary: "East Coast Meeting", Start: "2026-06-21T14:00:00-04:00", End: "2026-06-21T15:00:00-04:00"},
		// 23:00 UTC on Jun 21 = 16:00 Pacific on Jun 21 (same day, different time)
		{Summary: "UTC Event", Start: "2026-06-21T23:00:00Z", End: "2026-06-22T00:00:00Z"},
	}

	var buf bytes.Buffer
	err := renderDisplay(&buf, now, events, nil, "")
	if err != nil {
		t.Fatalf("render error: %v", err)
	}

	html := buf.String()

	// Eastern 14:00 should display as Pacific 11:00am
	if !strings.Contains(html, "11:00am") {
		t.Error("expected Eastern 14:00 to display as Pacific 11:00am")
	}
	if strings.Contains(html, "2:00pm") {
		t.Error("should NOT show Eastern time 2:00pm — should be converted to Pacific 11:00am")
	}

	// UTC 23:00 on Jun 21 should display as Pacific 4:00pm on Jun 21
	if !strings.Contains(html, "4:00pm") {
		t.Error("expected UTC 23:00 to display as Pacific 4:00pm")
	}

	if !strings.Contains(html, "East Coast Meeting") {
		t.Error("expected 'East Coast Meeting' in output")
	}
	if !strings.Contains(html, "UTC Event") {
		t.Error("expected 'UTC Event' in output")
	}
}

func TestRenderDisplayWithoutWeather(t *testing.T) {
	now := time.Date(2026, 6, 21, 10, 42, 0, 0, time.Local)
	events := []CalendarEvent{
		{Summary: "Pediatrician", Start: "2026-06-21T09:00:00", End: "2026-06-21T10:00:00"},
	}

	var buf bytes.Buffer
	err := renderDisplay(&buf, now, events, nil, "")
	if err != nil {
		t.Fatalf("render error: %v", err)
	}

	html := buf.String()

	// Page should still render without weather
	if !strings.Contains(html, "10:42am") {
		t.Error("expected time 10:42am in output")
	}
	if !strings.Contains(html, "Pediatrician") {
		t.Error("expected event 'Pediatrician' in output")
	}

	// Should NOT contain weather sidebar content (the <div class="weather"> section)
	if strings.Contains(html, `<div class="weather">`) {
		t.Error("expected no weather sidebar when weather is nil")
	}
	if strings.Contains(html, `<div class="weather-now">`) {
		t.Error("expected no weather-now section when weather is nil")
	}
}

func TestRenderDisplaySortsEventsChronologically(t *testing.T) {
	now := time.Date(2026, 6, 21, 8, 0, 0, 0, time.Local)
	events := []CalendarEvent{
		{Summary: "Late Morning", Start: "2026-06-21T10:00:00", End: "2026-06-21T11:00:00"},
		{Summary: "Early Morning", Start: "2026-06-21T09:00:00", End: "2026-06-21T10:00:00"},
		{Summary: "Afternoon", Start: "2026-06-21T14:00:00", End: "2026-06-21T15:00:00"},
	}

	var buf bytes.Buffer
	err := renderDisplay(&buf, now, events, nil, "")
	if err != nil {
		t.Fatalf("render error: %v", err)
	}

	html := buf.String()

	// With 12h format, "9:00am" must come before "10:00am" which must come before "2:00pm"
	earlyIdx := strings.Index(html, "Early Morning")
	lateIdx := strings.Index(html, "Late Morning")
	afternoonIdx := strings.Index(html, "Afternoon")

	if earlyIdx < 0 || lateIdx < 0 || afternoonIdx < 0 {
		t.Fatal("expected all three events in output")
	}
	if earlyIdx > lateIdx {
		t.Error("9:00am event should appear before 10:00am event")
	}
	if lateIdx > afternoonIdx {
		t.Error("10:00am event should appear before 2:00pm event")
	}
}

func TestRenderDisplayLandscapeMode(t *testing.T) {
	now := time.Date(2026, 6, 21, 10, 42, 0, 0, time.Local)
	events := []CalendarEvent{
		{Summary: "Pediatrician", Start: "2026-06-21T09:00:00", End: "2026-06-21T10:00:00"},
	}

	var buf bytes.Buffer
	err := renderDisplay(&buf, now, events, nil, "landscape")
	if err != nil {
		t.Fatalf("render error: %v", err)
	}

	html := buf.String()
	if !strings.Contains(html, `class="landscape"`) {
		t.Error("expected class=\"landscape\" on body when orientation=landscape")
	}
}

func TestRenderDisplayPortraitByDefault(t *testing.T) {
	now := time.Date(2026, 6, 21, 10, 42, 0, 0, time.Local)
	events := []CalendarEvent{
		{Summary: "Pediatrician", Start: "2026-06-21T09:00:00", End: "2026-06-21T10:00:00"},
	}

	var buf bytes.Buffer
	err := renderDisplay(&buf, now, events, nil, "")
	if err != nil {
		t.Fatalf("render error: %v", err)
	}

	html := buf.String()
	if strings.Contains(html, `class="landscape"`) {
		t.Error("expected no landscape class on body when orientation is empty")
	}
}
