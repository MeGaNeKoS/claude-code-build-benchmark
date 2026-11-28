package accounts

import (
	"errors"
	"strings"
	"testing"
)

func TestParseEmailRefusesWhatIsNotABareAddress(t *testing.T) {
	tooLong := strings.Repeat("a", 243) + "@example.com"
	rows := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "no domain", input: "ann"},
		{name: "display name form", input: "Ann <ann@example.com>"},
		{name: "trailing comment", input: "ann@example.com (Ann)"},
		{name: "255 characters", input: tooLong},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			if _, err := ParseEmail(row.input); !errors.Is(err, ErrInvalidEmail) {
				t.Fatalf("ParseEmail(%q) error = %v, want ErrInvalidEmail", row.input, err)
			}
		})
	}
}
