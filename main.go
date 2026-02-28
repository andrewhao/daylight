package main

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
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
		var events []CalendarEvent
		if fetcher != nil {
			var err error
			events, err = fetcher.FetchEvents()
			if err != nil {
				log.Printf("error fetching events: %v", err)
			}
		}

		var weatherData *WeatherData
		if weather != nil {
			var err error
			weatherData, err = weather.FetchWeather()
			if err != nil {
				log.Printf("error fetching weather: %v", err)
			}
		}

		now := time.Now().In(loc)

		var buf bytes.Buffer
		if err := renderDisplay(&buf, now, events, weatherData); err != nil {
			log.Printf("error rendering display: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(buf.Bytes())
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

	calendarID := os.Getenv("GOOGLE_CALENDAR_ID")
	if calendarID == "" {
		log.Fatal("GOOGLE_CALENDAR_ID environment variable is required")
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

	gcal, err := newGoogleCalendarFetcher(credJSON, calendarID, loc)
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
