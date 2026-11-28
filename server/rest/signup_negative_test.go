package rest

import (
	"net/http"
	"slices"
	"testing"
)

func TestSignUpRefusesWithProblemCodes(t *testing.T) {
	rig := newAccountsRig(t)
	mustSignUp(t, rig.handler, testEmail, testPassword)
	rows := []struct {
		name       string
		body       string
		status     int
		code       string
		fieldCodes []string
	}{
		{
			name:   "email already has an account",
			body:   credentialsBody(t, testEmail, testPassword),
			status: http.StatusConflict,
			code:   "email_taken",
		},
		{
			name:       "bad email and short password",
			body:       `{"email":"not-an-email","password":"short"}`,
			status:     http.StatusUnprocessableEntity,
			code:       "validation_failed",
			fieldCodes: []string{"email:invalid_email", "password:password_length"},
		},
		{
			name:       "missing fields count as empty",
			body:       `{}`,
			status:     http.StatusUnprocessableEntity,
			code:       "validation_failed",
			fieldCodes: []string{"email:invalid_email", "password:password_length"},
		},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			recorder := postJSON(rig.handler, testSignUpPath, row.body)

			if recorder.Code != row.status {
				t.Fatalf("status = %d, want %d; body %s", recorder.Code, row.status, recorder.Body.String())
			}
			problem := decodeProblem(t, recorder.Body)
			if problem.Code != row.code {
				t.Fatalf("code = %q, want %q", problem.Code, row.code)
			}
			if !slices.Equal(fieldCodesOf(problem.Errors), row.fieldCodes) {
				t.Fatalf("errors = %v, want %v", fieldCodesOf(problem.Errors), row.fieldCodes)
			}
			for _, fieldError := range problem.Errors {
				if fieldError.Detail == "" {
					t.Fatalf("field error %+v has no detail", fieldError)
				}
			}
		})
	}
}
