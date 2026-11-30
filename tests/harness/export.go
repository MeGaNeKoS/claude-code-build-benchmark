package harness

import (
	"bytes"
	"encoding/csv"
	"net/http"
	"net/url"
	"testing"
)

const exportBookingsPath = "/admin/exports/bookings.csv"

func (i *Instance) ExportBookings(t *testing.T, token string, query url.Values) Response {
	t.Helper()
	return i.Do(t, Request{Method: http.MethodGet, Path: exportBookingsPath + "?" + query.Encode(), Authorization: Bearer(token)})
}

func ReadCSV(t *testing.T, body []byte) [][]string {
	t.Helper()
	records, err := csv.NewReader(bytes.NewReader(body)).ReadAll()
	if err != nil {
		t.Fatalf("read csv body: %v", err)
	}
	return records
}
