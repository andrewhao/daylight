package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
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

func newMux(token string, fetcher calendarFetcher) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "ok")
	})

	displayPath := "/display/" + token
	mux.HandleFunc(displayPath, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "<html><body>Daylight</body></html>")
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

	handler := newMux(token, nil)

	log.Printf("Daylight starting on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}
