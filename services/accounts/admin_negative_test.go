package accounts

import (
	"context"
	"errors"
	"testing"
)

func TestEnsureAdminRefusesInvalidCredentialsBeforeStoring(t *testing.T) {
	const validEmail = "admin@example.com"
	const validPassword = "admin password one"
	rows := []struct {
		name     string
		email    string
		password string
		field    string
	}{
		{name: "email that is not an address", email: "not-an-address", password: validPassword, field: FieldEmail},
		{name: "password of eleven characters", email: validEmail, password: "eleven char", field: FieldPassword},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			store := newFakeStore()
			service := newTestService(t, store, &testClock{current: testStart})
			err := service.EnsureAdmin(context.Background(), row.email, row.password)
			var validation *ValidationError
			if !errors.As(err, &validation) {
				t.Fatalf("EnsureAdmin error = %v, want *ValidationError", err)
			}
			if !hasFieldProblem(validation, row.field) {
				t.Fatalf("problems = %+v, want a problem on %q", validation.Fields, row.field)
			}
			if writes := store.writeCount(); writes != 0 {
				t.Fatalf("store writes = %d, want 0", writes)
			}
		})
	}
}

func hasFieldProblem(validation *ValidationError, field string) bool {
	for _, problem := range validation.Fields {
		if problem.Field == field {
			return true
		}
	}
	return false
}
