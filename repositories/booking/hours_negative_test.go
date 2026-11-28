package booking

import "testing"

func TestDecodeHoursRefusesOutOfRangeValues(t *testing.T) {
	rows := []struct {
		label string
		text  string
	}{
		{label: "weekday below Sunday", text: "-1:8-18"},
		{label: "weekday above Saturday", text: "7:8-18"},
		{label: "open hour above 24", text: "1:25-26"},
		{label: "close hour above 24", text: "1:8-25"},
		{label: "negative open hour", text: "1:-1-18"},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			if _, err := decodeHours(row.text); err == nil {
				t.Fatalf("decodeHours(%q) succeeded, want an error", row.text)
			}
		})
	}
}
