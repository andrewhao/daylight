package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

type googleCalendarFetcher struct {
	service     *calendar.Service
	calendarIDs []string
	location    *time.Location
}

func newGoogleCalendarFetcher(credentialsJSON []byte, calendarIDs []string, location *time.Location) (*googleCalendarFetcher, error) {
	ctx := context.Background()
	srv, err := calendar.NewService(ctx, option.WithCredentialsJSON(credentialsJSON))
	if err != nil {
		return nil, fmt.Errorf("creating calendar service: %w", err)
	}
	return &googleCalendarFetcher{
		service:     srv,
		calendarIDs: calendarIDs,
		location:    location,
	}, nil
}

func (f *googleCalendarFetcher) FetchEvents() ([]CalendarEvent, error) {
	now := time.Now().In(f.location)
	timeMin, timeMax := calendarTimeRange(now)

	var allEvents []CalendarEvent
	var lastErr error

	for _, calendarID := range f.calendarIDs {
		log.Printf("[calendar] querying Google Calendar %s, range %s to %s", calendarID, timeMin, timeMax)

		events, err := f.service.Events.List(calendarID).
			ShowDeleted(false).
			SingleEvents(true).
			TimeMin(timeMin).
			TimeMax(timeMax).
			OrderBy("startTime").
			Do()
		if err != nil {
			log.Printf("[calendar] error fetching calendar %s: %v", calendarID, err)
			lastErr = err
			continue
		}

		log.Printf("[calendar] Google API returned %d events from %s", len(events.Items), calendarID)
		for i, item := range events.Items {
			if item.Start.Date != "" {
				log.Printf("[calendar]   [%d] all-day: %q start=%s", i, item.Summary, item.Start.Date)
			} else {
				log.Printf("[calendar]   [%d] timed: %q start=%s", i, item.Summary, item.Start.DateTime)
			}
		}

		allEvents = append(allEvents, parseEventsResponse(events)...)
	}

	if len(allEvents) == 0 && lastErr != nil {
		return nil, fmt.Errorf("fetching events: %w", lastErr)
	}

	return allEvents, nil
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

func calendarTimeRange(now time.Time) (string, string) {
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endOfRange := startOfDay.AddDate(0, 0, 8).Add(-time.Second)

	return startOfDay.Format(time.RFC3339), endOfRange.Format(time.RFC3339)
}

// Cache wrapper to avoid hitting Google API on every page refresh
type cachedFetcher struct {
	mu        sync.Mutex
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
	c.mu.Lock()
	defer c.mu.Unlock()

	if time.Since(c.lastFetch) < c.cacheTTL && c.events != nil {
		log.Printf("[calendar] serving %d cached events (age: %s)", len(c.events), time.Since(c.lastFetch).Round(time.Second))
		return c.events, nil
	}

	log.Printf("[calendar] cache miss, fetching fresh events")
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
