package accounts

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestSignUpReportsEveryBadFieldTogether(t *testing.T) {
	rows := []struct {
		name       string
		email      string
		password   string
		wantFields []FieldProblem
	}{
		{
			name:       "bad email only",
			email:      "ann",
			password:   strings.Repeat("a", 12),
			wantFields: []FieldProblem{{Field: "email", Code: "invalid_email"}},
		},
		{
			name:       "bad password only",
			email:      "ann@example.com",
			password:   "short",
			wantFields: []FieldProblem{{Field: "password", Code: "password_length"}},
		},
		{
			name:     "both bad",
			email:    "ann",
			password: "short",
			wantFields: []FieldProblem{
				{Field: "email", Code: "invalid_email"},
				{Field: "password", Code: "password_length"},
			},
		},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			service := newTestService(t, newFakeStore(), &testClock{current: testStart})

			_, err := service.SignUp(context.Background(), row.email, row.password)

			var validation *ValidationError
			if !errors.As(err, &validation) {
				t.Fatalf("SignUp error = %v, want *ValidationError", err)
			}
			if !reflect.DeepEqual(validation.Fields, row.wantFields) {
				t.Fatalf("fields = %+v, want %+v", validation.Fields, row.wantFields)
			}
		})
	}
}

func TestSignUpReturnsErrEmailTakenFromStore(t *testing.T) {
	service := newTestService(t, newFakeStore(), &testClock{current: testStart})
	mustSignUp(t, service, "ann@example.com", "correct horse battery")

	_, err := service.SignUp(context.Background(), "ANN@example.com", "correct horse battery")

	if !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("second SignUp error = %v, want ErrEmailTaken", err)
	}
}
