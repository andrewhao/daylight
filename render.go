package main

import (
	"embed"
	"fmt"
	"html/template"
	"io"
	"sort"
	"time"
)

//go:embed templates/*.html
var templateFS embed.FS

var displayTemplate = template.Must(template.ParseFS(templateFS, "templates/display.html"))

type displayData struct {
	Time string
	Date string
	Days []dayGroup
}

type dayGroup struct {
	Label  string
	Events []displayEvent
}

type displayEvent struct {
	TimeStr string
	Summary string
	AllDay  bool
}

func renderDisplay(w io.Writer, now time.Time, events []CalendarEvent) error {
	data := displayData{
		Time: now.Format("15:04"),
		Date: now.Format("Mon Jan 2"),
	}

	// Group events by day for 7 days
	grouped := groupEventsByDay(now, events)
	data.Days = grouped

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
			days[i].Label = day.Format("MON JAN 2")
		}
	}

	for _, ev := range events {
		var evTime time.Time
		var err error

		if ev.AllDay {
			evTime, err = time.Parse("2006-01-02", ev.Start)
		} else {
			evTime, err = time.ParseInLocation("2006-01-02T15:04:05", ev.Start, now.Location())
		}
		if err != nil {
			continue
		}

		evDay := time.Date(evTime.Year(), evTime.Month(), evTime.Day(), 0, 0, 0, 0, now.Location())
		dayIndex := int(evDay.Sub(today).Hours() / 24)
		if dayIndex < 0 || dayIndex >= 7 {
			continue
		}

		de := displayEvent{
			Summary: ev.Summary,
			AllDay:  ev.AllDay,
		}
		if !ev.AllDay {
			de.TimeStr = evTime.Format("15:04")
		}
		days[dayIndex].Events = append(days[dayIndex].Events, de)
	}

	// Sort events within each day by time
	for i := range days {
		sort.Slice(days[i].Events, func(a, b int) bool {
			if days[i].Events[a].AllDay != days[i].Events[b].AllDay {
				return days[i].Events[a].AllDay
			}
			return days[i].Events[a].TimeStr < days[i].Events[b].TimeStr
		})
	}

	return days
}

func formatDayLabel(day time.Time, today time.Time) string {
	diff := int(day.Sub(today).Hours() / 24)
	switch diff {
	case 0:
		return "TODAY"
	case 1:
		return "TOMORROW"
	default:
		return fmt.Sprintf("%s %s %d", day.Format("MON"), day.Format("JAN"), day.Day())
	}
}
