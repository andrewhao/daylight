package main

import (
	"embed"
	"html/template"
	"io"
	"log"
	"sort"
	"strings"
	"time"
)

//go:embed templates/*.html
var templateFS embed.FS

var displayTemplate = template.Must(template.ParseFS(templateFS, "templates/display.html"))

type displayData struct {
	Time      string
	Date      string
	Days      []dayGroup
	Weather   *weatherDisplayData // nil if weather unavailable
	Landscape bool
}

type weatherDisplayData struct {
	TempF     int
	Condition string
	Forecast  []weatherHourDisplay
}

type weatherHourDisplay struct {
	Hour      string // "11a", "12p", etc
	TempF     int
	Condition string
}

type dayGroup struct {
	Label  string
	Events []displayEvent
}

type displayEvent struct {
	TimeStr string
	Summary string
	AllDay  bool
	sortKey string // 24h format for correct chronological sorting
}

func renderDisplay(w io.Writer, now time.Time, events []CalendarEvent, weather *WeatherData, orientation string) error {
	data := displayData{
		Time:      now.Format("3:04pm"),
		Date:      now.Format("Mon Jan 2"),
		Landscape: orientation == "landscape",
	}

	// Group events by day for 7 days
	grouped := groupEventsByDay(now, events)
	data.Days = grouped

	// Convert WeatherData to weatherDisplayData for the template
	if weather != nil {
		wd := &weatherDisplayData{
			TempF:     weather.Current.TempF,
			Condition: weather.Current.Condition,
		}
		for _, h := range weather.HourlyForecast {
			wd.Forecast = append(wd.Forecast, weatherHourDisplay{
				Hour:      h.Hour,
				TempF:     h.TempF,
				Condition: h.Condition,
			})
		}
		data.Weather = wd
	}

	totalEvents := 0
	for _, d := range data.Days {
		totalEvents += len(d.Events)
	}
	log.Printf("[render] rendering %d events across 7 days, weather=%v", totalEvents, data.Weather != nil)

	return displayTemplate.Execute(w, data)
}

func groupEventsByDay(now time.Time, events []CalendarEvent) []dayGroup {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	days := make([]dayGroup, 7)

	for i := 0; i < 7; i++ {
		day := today.AddDate(0, 0, i)
		switch i {
		case 0:
			days[i].Label = "TODAY"
		case 1:
			days[i].Label = "TOMORROW"
		default:
			days[i].Label = strings.ToUpper(day.Format("Mon Jan 2"))
		}
	}

	// Pre-compute the year/month/day for each of the 7 days to avoid
	// DST-fragile hours/24 arithmetic.
	type ymd struct{ y int; m time.Month; d int }
	dayYMD := make([]ymd, 7)
	for i := 0; i < 7; i++ {
		day := today.AddDate(0, 0, i)
		dayYMD[i] = ymd{day.Year(), day.Month(), day.Day()}
	}

	for _, ev := range events {
		var evTime time.Time
		var err error

		if ev.AllDay {
			evTime, err = time.Parse("2006-01-02", ev.Start)
		} else {
			// Google Calendar returns RFC3339 with timezone offset (e.g. "2026-06-21T09:00:00-07:00")
			evTime, err = time.Parse(time.RFC3339, ev.Start)
			if err != nil {
				// Fall back to bare format without timezone offset
				evTime, err = time.ParseInLocation("2006-01-02T15:04:05", ev.Start, now.Location())
			}
		}
		if err != nil {
			log.Printf("[render] skipping event %q: failed to parse start %q: %v", ev.Summary, ev.Start, err)
			continue
		}

		// Convert to user's local timezone so times display correctly
		// and events bucket into the right day
		if !ev.AllDay {
			evTime = evTime.In(now.Location())
		}

		evY, evM, evD := evTime.Year(), evTime.Month(), evTime.Day()
		dayIndex := -1
		for i, d := range dayYMD {
			if evY == d.y && evM == d.m && evD == d.d {
				dayIndex = i
				break
			}
		}
		if dayIndex < 0 {
			log.Printf("[render] skipping event %q: date %d-%02d-%02d outside 7-day window", ev.Summary, evY, evM, evD)
			continue
		}

		de := displayEvent{
			Summary: ev.Summary,
			AllDay:  ev.AllDay,
		}
		if !ev.AllDay {
			de.TimeStr = evTime.Format("3:04pm")
			de.sortKey = evTime.Format("15:04")
		}
		days[dayIndex].Events = append(days[dayIndex].Events, de)
	}

	// Sort events within each day by time
	for i := range days {
		sort.Slice(days[i].Events, func(a, b int) bool {
			if days[i].Events[a].AllDay != days[i].Events[b].AllDay {
				return days[i].Events[a].AllDay
			}
			return days[i].Events[a].sortKey < days[i].Events[b].sortKey
		})
	}

	return days
}
