package rest

import "time"

func formatInstant(instant time.Time, location *time.Location) string {
	return instant.In(location).Format(time.RFC3339)
}
