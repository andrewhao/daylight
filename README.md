# Daylight

Kindle Paperwhite wall display showing a family calendar, clock, and weather.

## Environment Variables

### Required

| Variable | Description |
|---|---|
| `DAYLIGHT_TOKEN` | Secret path token for the display URL (`/display/<token>`) |
| `GOOGLE_CALENDAR_IDS` | Comma-separated Google Calendar IDs (e.g. `alice@gmail.com,family123@group.calendar.google.com`) |
| `GOOGLE_CREDENTIALS_JSON` | Google service account credentials JSON |

### Optional

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP server port |
| `TZ` | `America/Los_Angeles` | Timezone for display rendering |
| `WEATHER_LAT` | | Latitude for weather (enables weather when set with `WEATHER_LON`) |
| `WEATHER_LON` | | Longitude for weather (enables weather when set with `WEATHER_LAT`) |
