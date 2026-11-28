package config

import "strings"

type VariableProblem struct {
	Variable string
	Reason   string
}

type Error struct {
	Problems []VariableProblem
}

func (e *Error) Error() string {
	parts := make([]string, 0, len(e.Problems))
	for _, problem := range e.Problems {
		parts = append(parts, problem.Variable+": "+problem.Reason)
	}
	return "invalid configuration: " + strings.Join(parts, "; ")
}

func collectProblems(problems ...*VariableProblem) error {
	var found []VariableProblem
	for _, problem := range problems {
		if problem != nil {
			found = append(found, *problem)
		}
	}
	if len(found) == 0 {
		return nil
	}
	return &Error{Problems: found}
}
