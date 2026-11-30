package accounts_test

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"roombooking/tests/harness"
)

const (
	passwordField      = "password"
	emailField         = "email"
	emailTakenCode     = "email_taken"
	invalidFieldCode   = "invalid_field"
	invalidRequestCode = "invalid_request"
	raceAttempts       = 2
)

func TestSignUpRefusesPasswordOutsideLengthBounds(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	rows := []struct {
		name     string
		password string
	}{
		{name: "11 ASCII characters", password: strings.Repeat("a", 11)},
		{name: "129 ASCII characters", password: strings.Repeat("a", 129)},
		{name: "11 multibyte characters", password: strings.Repeat("é", 11)},
	}
	for index, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			email := fmt.Sprintf("refuse-%d@example.test", index)
			response := postAccount(t, instance, email, row.password)
			problem := response.RequireFieldProblem(t, http.StatusBadRequest, invalidFieldCode)
			requireFirstFieldError(t, problem, passwordField)
		})
	}
}

func TestSignUpRefusesInvalidEmail(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	rows := []struct {
		name  string
		email string
	}{
		{name: "not an address", email: "not-an-email"},
		{name: "display name form", email: "Ana <ana@example.com>"},
		{name: "empty string", email: ""},
		{name: "255 characters", email: emailOfLength(255)},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			response := postAccount(t, instance, row.email, anaPassword)
			problem := response.RequireFieldProblem(t, http.StatusBadRequest, invalidFieldCode)
			requireFirstFieldError(t, problem, emailField)
		})
	}
}

func TestSignUpRefusesEmailAlreadyRegistered(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	postAccount(t, instance, anaEmail, anaPassword).RequireStatus(t, http.StatusCreated)
	rows := []struct {
		name  string
		email string
	}{
		{name: "same case", email: anaEmail},
		{name: "upper case", email: "ANA@EXAMPLE.COM"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			postAccount(t, instance, row.email, anaPassword).RequireProblem(t, http.StatusConflict, emailTakenCode)
		})
	}
}

func TestSignUpRefusesMalformedBodies(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	rows := []struct {
		name string
		body string
	}{
		{name: "missing password", body: `{"email":"ana@example.com"}`},
		{name: "missing email", body: `{"password":"twelve-chars"}`},
		{name: "email is a number", body: `{"email":5,"password":"twelve-chars"}`},
		{name: "null body", body: `null`},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			response := instance.Do(t, harness.Request{Method: http.MethodPost, Path: "/accounts", Body: row.body})
			response.RequireProblem(t, http.StatusBadRequest, invalidRequestCode)
		})
	}
}

func TestConcurrentSignUpsWithSameEmailCreateOneAccount(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	body := harness.JSONBody(t, map[string]string{"email": anaEmail, "password": anaPassword})
	responses := make([]harness.Response, raceAttempts)
	errs := make([]error, raceAttempts)
	start := make(chan struct{})
	var wait sync.WaitGroup
	for index := range raceAttempts {
		wait.Go(func() {
			<-start
			responses[index], errs[index] = instance.TryDo(harness.Request{Method: http.MethodPost, Path: "/accounts", Body: body})
		})
	}
	close(start)
	wait.Wait()
	created, taken := 0, 0
	for index, response := range responses {
		if errs[index] != nil {
			t.Fatalf("sign up %d: %v", index, errs[index])
		}
		switch response.Status {
		case http.StatusCreated:
			created++
		case http.StatusConflict:
			taken++
			response.RequireProblem(t, http.StatusConflict, emailTakenCode)
		default:
			t.Errorf("sign up %d status %d, want 201 or 409: %s", index, response.Status, response.Body)
		}
	}
	if created != 1 || taken != 1 {
		t.Errorf("created %d and taken %d, want exactly one of each", created, taken)
	}
	if rows := instance.CountAccountsWithEmail(t, anaEmail); rows != 1 {
		t.Errorf("database holds %d rows for the email, want 1", rows)
	}
}

func requireFirstFieldError(t *testing.T, problem harness.Problem, field string) {
	t.Helper()
	if len(problem.Errors) == 0 {
		t.Fatalf("no field errors, want one naming %s", field)
	}
	if got := problem.Errors[0].Field; got != field {
		t.Errorf("first field error names %q, want %q", got, field)
	}
}
