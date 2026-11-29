package rest

import (
	"strings"
	"testing"
)

func TestTruncateForLogCutsAtLimitOnUTF8Boundary(t *testing.T) {
	rows := []struct {
		name string
		text string
		want string
	}{
		{name: "short text is kept", text: "/healthz", want: "/healthz"},
		{name: "text at the limit is kept", text: strings.Repeat("a", maxLoggedTextBytes), want: strings.Repeat("a", maxLoggedTextBytes)},
		{name: "text past the limit is cut", text: strings.Repeat("a", maxLoggedTextBytes+1), want: strings.Repeat("a", maxLoggedTextBytes)},
		{name: "cut never splits a rune", text: strings.Repeat("a", maxLoggedTextBytes-1) + "é", want: strings.Repeat("a", maxLoggedTextBytes-1)},
	}

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			if got := truncateForLog(row.text); got != row.want {
				t.Errorf("truncateForLog length %d = length %d, want length %d", len(row.text), len(got), len(row.want))
			}
		})
	}
}
