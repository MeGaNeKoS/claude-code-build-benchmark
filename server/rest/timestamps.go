package rest

import "time"

func formatTimestamp(at time.Time, location *time.Location) string {
	return at.In(location).Format(time.RFC3339)
}
