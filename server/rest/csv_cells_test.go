package rest

import "testing"

func TestNeutralizeFormulaPrefixesOnlyRiskyLeadingCharacters(t *testing.T) {
	tests := []struct {
		name string
		cell string
		want string
	}{
		{name: "equals sign", cell: `=HYPERLINK("x")`, want: `'=HYPERLINK("x")`},
		{name: "plus sign", cell: "+1@example.com", want: "'+1@example.com"},
		{name: "minus sign", cell: "-2+3", want: "'-2+3"},
		{name: "at sign", cell: "@SUM(A1)", want: "'@SUM(A1)"},
		{name: "tab", cell: "\tcell", want: "'\tcell"},
		{name: "carriage return", cell: "\rcell", want: "'\rcell"},
		{name: "empty cell", cell: "", want: ""},
		{name: "ordinary cell", cell: "Front room", want: "Front room"},
		{name: "risky character not leading", cell: "a=b", want: "a=b"},
		{name: "comma and quote", cell: `a, "b"`, want: `a, "b"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := neutralizeFormula(tc.cell); got != tc.want {
				t.Errorf("neutralizeFormula(%q) = %q, want %q", tc.cell, got, tc.want)
			}
		})
	}
}
