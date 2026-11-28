package accounts

import (
	"strings"
	"testing"
)

func TestParseEmailNormalizesBareAddress(t *testing.T) {
	longestAccepted := strings.Repeat("a", 242) + "@example.com"
	rows := []struct {
		name  string
		input string
		want  Email
	}{
		{name: "trims spaces and lowercases", input: " Ann@Example.COM ", want: "ann@example.com"},
		{name: "keeps plus tags and dots", input: "a.b+c@d.example", want: "a.b+c@d.example"},
		{name: "accepts 254 characters", input: longestAccepted, want: Email(longestAccepted)},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			got, err := ParseEmail(row.input)
			if err != nil {
				t.Fatalf("ParseEmail(%q): %v", row.input, err)
			}
			if got != row.want {
				t.Fatalf("ParseEmail(%q) = %q, want %q", row.input, got, row.want)
			}
		})
	}
}
