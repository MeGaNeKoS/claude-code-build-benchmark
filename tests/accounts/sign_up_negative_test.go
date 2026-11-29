package accounts

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"roombooking/tests/testapp"
)

const (
	validPassword      = "correct horse battery"
	requestInvalidCode = "request_invalid"
	validationCode     = "validation_failed"
	emailTakenCode     = "email_taken"
)

func TestSignUpRefusesInvalidFields(t *testing.T) {
	t.Parallel()
	rows := []struct {
		name     string
		email    string
		password string
		fields   []string
	}{
		{name: "email empty after trimming", email: "   ", password: validPassword, fields: []string{"email"}},
		{name: "email without a domain", email: "ann", password: validPassword, fields: []string{"email"}},
		{name: "email with a display name", email: "Ann <ann@example.com>", password: validPassword, fields: []string{"email"}},
		{name: "email with two at signs", email: "a@b@c", password: validPassword, fields: []string{"email"}},
		{name: "two addresses in one email", email: "ann@example.com, bob@example.com", password: validPassword, fields: []string{"email"}},
		{name: "email over 254 bytes", email: strings.Repeat("a", 243) + "@example.com", password: validPassword, fields: []string{"email"}},
		{name: "password of 11 characters", email: "ann@example.com", password: strings.Repeat("a", 11), fields: []string{"password"}},
		{name: "password of 129 characters", email: "ann@example.com", password: strings.Repeat("a", 129), fields: []string{"password"}},
		{name: "both email and password wrong", email: "ann", password: strings.Repeat("a", 11), fields: []string{"email", "password"}},
	}

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			program := testapp.New(t, testapp.Options{})

			got := postSignUp(t, program.Server.URL, signUpBody(t, row.email, row.password))

			if got.status != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusUnprocessableEntity, got.body)
			}
			problem := decodeProblem(t, got)
			if problem.Code != validationCode {
				t.Errorf("code = %q, want %q", problem.Code, validationCode)
			}
			if fields := fieldNamesOf(problem.Errors); !slices.Equal(fields, row.fields) {
				t.Errorf("error fields = %v, want %v", fields, row.fields)
			}
		})
	}
}

func TestSignUpRefusesTakenEmailInAnyCase(t *testing.T) {
	t.Parallel()
	rows := []struct {
		name  string
		email string
	}{
		{name: "same email again", email: "ann@example.com"},
		{name: "same email in upper case", email: "ANN@example.com"},
		{name: "same email padded and mixed case", email: " Ann@Example.com "},
	}

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			program := testapp.New(t, testapp.Options{})
			first := postSignUp(t, program.Server.URL, signUpBody(t, "ann@example.com", validPassword))
			if first.status != http.StatusCreated {
				t.Fatalf("first sign up status = %d, want %d; body %s", first.status, http.StatusCreated, first.body)
			}

			got := postSignUp(t, program.Server.URL, signUpBody(t, row.email, validPassword))

			if got.status != http.StatusConflict {
				t.Fatalf("second sign up status = %d, want %d; body %s", got.status, http.StatusConflict, got.body)
			}
			if code := decodeProblem(t, got).Code; code != emailTakenCode {
				t.Errorf("code = %q, want %q", code, emailTakenCode)
			}
		})
	}
}

func TestSignUpRefusesMalformedBodies(t *testing.T) {
	t.Parallel()
	rows := []struct {
		name string
		body string
	}{
		{name: "not JSON", body: `not json`},
		{name: "JSON array instead of object", body: `["ann@example.com","correct horse battery"]`},
		{name: "JSON null", body: `null`},
		{name: "unknown field", body: `{"email":"ann@example.com","password":"correct horse battery","role":"admin"}`},
		{name: "object followed by more JSON", body: `{"email":"ann@example.com","password":"correct horse battery"}{}`},
	}

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			program := testapp.New(t, testapp.Options{})

			got := postSignUp(t, program.Server.URL, []byte(row.body))

			if got.status != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusBadRequest, got.body)
			}
			if code := decodeProblem(t, got).Code; code != requestInvalidCode {
				t.Errorf("code = %q, want %q", code, requestInvalidCode)
			}
		})
	}
}

func fieldNamesOf(fields []fieldReply) []string {
	names := make([]string, 0, len(fields))
	for _, field := range fields {
		names = append(names, field.Field)
	}
	slices.Sort(names)
	return names
}
