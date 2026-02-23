package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

type googleCalendarFetcher struct {
	service    *calendar.Service
	calendarID string
	location   *time.Location
}

func newGoogleCalendarFetcher(credentialsJSON []byte, calendarID string, location *time.Location) (*googleCalendarFetcher, error) {
	ctx := context.Background()
	srv, err := calendar.NewService(ctx, option.WithCredentialsJSON(credentialsJSON))
	if err != nil {
		return nil, fmt.Errorf("creating calendar service: %w", err)
	}
	return &googleCalendarFetcher{
		service:    srv,
		calendarID: calendarID,
		location:   location,
	}, nil
}

func (f *googleCalendarFetcher) FetchEvents() ([]CalendarEvent, error) {
	now := time.Now().In(f.location)
	timeMin, timeMax := calendarTimeRange(now)

	events, err := f.service.Events.List(f.calendarID).
		ShowDeleted(false).
		SingleEvents(true).
		TimeMin(timeMin).
		TimeMax(timeMax).
		OrderBy("startTime").
		Do()
	if err != nil {
		return nil, fmt.Errorf("fetching events: %w", err)
	}

	return parseEventsResponse(events), nil
}

func parseEventsResponse(events *calendar.Events) []CalendarEvent {
	var result []CalendarEvent
	for _, item := range events.Items {
		ev := CalendarEvent{
			Summary: item.Summary,
		}
		if item.Start.Date != "" {
			ev.AllDay = true
			ev.Start = item.Start.Date
			ev.End = item.End.Date
		} else {
			ev.Start = item.Start.DateTime
			ev.End = item.End.DateTime
		}
		result = append(result, ev)
	}
	return result
}

func parseCalendarResponse(response map[string]interface{}) ([]CalendarEvent, error) {
	items, ok := response["items"].([]map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid items field")
	}

	var events []CalendarEvent
	for _, item := range items {
		ev := CalendarEvent{
			Summary: item["summary"].(string),
		}
		start := item["start"].(map[string]string)
		end := item["end"].(map[string]string)

		if date, ok := start["date"]; ok {
			ev.AllDay = true
			ev.Start = date
			ev.End = end["date"]
		} else {
			ev.Start = start["dateTime"]
			ev.End = end["dateTime"]
		}
		events = append(events, ev)
	}
	return events, nil
}

func calendarTimeRange(now time.Time) (string, string) {
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endOfRange := startOfDay.AddDate(0, 0, 8).Add(-time.Second)

	return startOfDay.Format(time.RFC3339), endOfRange.Format(time.RFC3339)
}

// Cache wrapper to avoid hitting Google API on every page refresh
type cachedFetcher struct {
	inner     calendarFetcher
	events    []CalendarEvent
	lastFetch time.Time
	cacheTTL  time.Duration
}

func newCachedFetcher(inner calendarFetcher, ttl time.Duration) *cachedFetcher {
	return &cachedFetcher{
		inner:    inner,
		cacheTTL: ttl,
	}
}

func (c *cachedFetcher) FetchEvents() ([]CalendarEvent, error) {
	if time.Since(c.lastFetch) < c.cacheTTL && c.events != nil {
		return c.events, nil
	}

	events, err := c.inner.FetchEvents()
	if err != nil {
		// Return stale cache on error
		if c.events != nil {
			log.Printf("calendar fetch error (serving stale): %v", err)
			return c.events, nil
		}
		return nil, err
	}

	c.events = events
	c.lastFetch = time.Now()
	return events, nil
}
