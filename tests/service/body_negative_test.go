package service_test

import (
	"net/http"
	"strings"
	"testing"

	"roombooking/tests/harness"
)

const (
	bodyLimitBytes     = 64 << 10
	validSignUpObject  = `{"email":"carol@example.test","password":"correct-horse-battery-staple"}`
	unknownFieldObject = `{"email":"carol@example.test","password":"correct-horse-battery-staple","extra":true}`
)

func oversizedSignUpBody() string {
	return validSignUpObject + strings.Repeat(" ", bodyLimitBytes+1-len(validSignUpObject))
}

func TestSignUpRefusesBadBodies(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	rows := []struct {
		name   string
		body   string
		status int
		code   string
	}{
		{name: "one byte over 64 KiB", body: oversizedSignUpBody(), status: http.StatusRequestEntityTooLarge, code: "request_too_large"},
		{name: "not JSON", body: "{", status: http.StatusBadRequest, code: "invalid_request"},
		{name: "unknown field", body: unknownFieldObject, status: http.StatusBadRequest, code: "invalid_request"},
		{name: "trailing data", body: validSignUpObject + " {}", status: http.StatusBadRequest, code: "invalid_request"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			response := instance.Do(t, harness.Request{Method: http.MethodPost, Path: "/accounts", Body: row.body})
			response.RequireProblem(t, row.status, row.code)
		})
	}
}
