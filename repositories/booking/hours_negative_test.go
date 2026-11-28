package booking

import "testing"

func TestDecodeHoursRefusesMalformedAndOutOfRangeValues(t *testing.T) {
	rows := []struct {
		label string
		text  string
	}{
		{label: "malformed JSON", text: `not json`},
		{label: "weekday above Saturday", text: `{"7":{"open":8,"close":18}}`},
		{label: "weekday key not a number", text: `{"x":{"open":8,"close":18}}`},
		{label: "negative open hour", text: `{"1":{"open":-1,"close":18}}`},
		{label: "close hour above 24", text: `{"1":{"open":8,"close":25}}`},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			if _, err := decodeHours(row.text); err == nil {
				t.Fatalf("decodeHours(%q) succeeded, want an error", row.text)
			}
		})
	}
}
