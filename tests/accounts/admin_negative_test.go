package accounts_test

import (
	"net/http"
	"testing"

	"roombooking/tests/harness"
)

const taggedAdminEmail = "admin+ops@example.test"

func TestNonAdminAccountsCannotCreateRooms(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	rows := []struct {
		name  string
		email string
	}{
		{name: "ordinary account", email: anaEmail},
		{name: "admin email with a +tag", email: taggedAdminEmail},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			instance.SignUp(t, row.email, anaPassword)
			token := instance.SignIn(t, row.email, anaPassword)
			createRoomWith(t, instance, token).RequireProblem(t, http.StatusForbidden, "forbidden")
		})
	}
}

func TestAdminPasswordNotReplacedByRestart(t *testing.T) {
	first := harness.Start(t, harness.Options{})
	if err := first.Program.Close(); err != nil {
		t.Fatalf("close first program: %v", err)
	}
	second := harness.Start(t, harness.Options{DBPath: first.DBPath, AdminPassword: replacementAdminPassword})
	body := harness.JSONBody(t, map[string]string{"email": harness.AdminEmail, "password": replacementAdminPassword})
	second.Do(t, harness.Request{Method: http.MethodPost, Path: "/sessions", Body: body}).RequireProblem(t, http.StatusUnauthorized, invalidCredentialsCode)
}
