package rest

import "strings"

const (
	formulaPrefix          = "'"
	riskyLeadingCharacters = "=+-@\t\r"
)

func neutralizeFormula(cell string) string {
	if cell == "" || strings.IndexByte(riskyLeadingCharacters, cell[0]) < 0 {
		return cell
	}
	return formulaPrefix + cell
}
