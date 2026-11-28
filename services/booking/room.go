package booking

import (
	"strings"
	"time"
	"unicode/utf8"
)

const (
	nameMinRunes = 1
	nameMaxRunes = 100
	capacityMin  = 1
	capacityMax  = 500
)

type RoomID string

func RoomNameKey(name string) string {
	return strings.ToLower(name)
}

type RoomInput struct {
	Name     string
	Capacity int
	Hours    OpeningHours
}

type Room struct {
	ID        RoomID
	Name      string
	Capacity  int
	Hours     OpeningHours
	CreatedAt time.Time
}

func checkRoom(input RoomInput) (RoomInput, error) {
	name := strings.TrimSpace(input.Name)
	var problems []FieldProblem
	if problem := checkName(name); problem != nil {
		problems = append(problems, *problem)
	}
	if problem := checkCapacity(input.Capacity); problem != nil {
		problems = append(problems, *problem)
	}
	problems = append(problems, checkOpeningHours(input.Hours)...)
	if len(problems) > 0 {
		return RoomInput{}, &ValidationError{Fields: problems}
	}
	return RoomInput{Name: name, Capacity: input.Capacity, Hours: input.Hours}, nil
}

func checkName(name string) *FieldProblem {
	runes := utf8.RuneCountInString(name)
	if runes < nameMinRunes || runes > nameMaxRunes {
		return &FieldProblem{Field: fieldName, Code: codeNameLength}
	}
	return nil
}

func checkCapacity(capacity int) *FieldProblem {
	if capacity < capacityMin || capacity > capacityMax {
		return &FieldProblem{Field: fieldCapacity, Code: codeCapacityRange}
	}
	return nil
}
