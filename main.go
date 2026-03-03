package main

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type calendarFetcher interface {
	FetchEvents() ([]CalendarEvent, error)
}

type CalendarEvent struct {
	Summary string
	Start   string
	End     string
	AllDay  bool
}

func newMux(token string, fetcher calendarFetcher, weather weatherFetcher, loc *time.Location) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "ok")
	})

	displayPath := "/display/" + token
	mux.HandleFunc(displayPath, func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[display] request from %s", r.RemoteAddr)

		var events []CalendarEvent
		if fetcher != nil {
			var err error
			events, err = fetcher.FetchEvents()
			if err != nil {
				log.Printf("[calendar] error fetching events: %v", err)
			} else {
				log.Printf("[calendar] fetched %d events", len(events))
			}
		}

		var weatherData *WeatherData
		if weather != nil {
			var err error
			weatherData, err = weather.FetchWeather()
			if err != nil {
				log.Printf("[weather] error fetching weather: %v", err)
			} else {
				log.Printf("[weather] current: %d°F %s, %d hourly forecasts",
					weatherData.Current.TempF, weatherData.Current.Condition, len(weatherData.HourlyForecast))
			}
		}

		orientation := r.URL.Query().Get("orientation")
		now := time.Now().In(loc)
		log.Printf("[display] rendering at %s (%s)", now.Format("2006-01-02 15:04:05"), now.Location())

		var buf bytes.Buffer
		if err := renderDisplay(&buf, now, events, weatherData, orientation); err != nil {
			log.Printf("[render] error rendering display: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(buf.Bytes())
		log.Printf("[display] served %d bytes", buf.Len())
	})

	return mux
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	token := os.Getenv("DAYLIGHT_TOKEN")
	if token == "" {
		log.Fatal("DAYLIGHT_TOKEN environment variable is required")
	}

	var calendarIDs []string
	for _, id := range strings.Split(os.Getenv("GOOGLE_CALENDAR_IDS"), ",") {
		id = strings.TrimSpace(id)
		if id != "" {
			calendarIDs = append(calendarIDs, id)
		}
	}
	if len(calendarIDs) == 0 {
		log.Fatal("GOOGLE_CALENDAR_IDS environment variable is required")
	}

	credJSON := []byte(os.Getenv("GOOGLE_CREDENTIALS_JSON"))
	if len(credJSON) == 0 {
		log.Fatal("GOOGLE_CREDENTIALS_JSON environment variable is required")
	}

	tzName := os.Getenv("TZ")
	if tzName == "" {
		tzName = "America/Los_Angeles"
	}
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		log.Fatalf("invalid timezone %s: %v", tzName, err)
	}

	gcal, err := newGoogleCalendarFetcher(credJSON, calendarIDs, loc)
	if err != nil {
		log.Fatalf("creating calendar fetcher: %v", err)
	}

	fetcher := newCachedFetcher(gcal, 5*time.Minute)

	var weather weatherFetcher
	weatherLat := os.Getenv("WEATHER_LAT")
	weatherLon := os.Getenv("WEATHER_LON")
	if weatherLat != "" && weatherLon != "" {
		lat, err := strconv.ParseFloat(weatherLat, 64)
		if err != nil {
			log.Fatalf("invalid WEATHER_LAT %q: %v", weatherLat, err)
		}
		lon, err := strconv.ParseFloat(weatherLon, 64)
		if err != nil {
			log.Fatalf("invalid WEATHER_LON %q: %v", weatherLon, err)
		}
		omf := &openMeteoFetcher{lat: lat, lon: lon, location: loc}
		weather = newCachedWeatherFetcher(omf, 15*time.Minute)
		log.Printf("Weather enabled: lat=%f lon=%f", lat, lon)
	}

	handler := newMux(token, fetcher, weather, loc)

	log.Printf("Daylight starting on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}
