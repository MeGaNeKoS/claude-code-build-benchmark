package accounts_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"roombooking/tests/harness"
)

const (
	anaEmailAsSent = "  Ana@Example.COM "
	anaEmail       = "ana@example.com"
	anaPassword    = "twelve-chars"
	hashPrefix     = "pbkdf2-sha256$600000$"
	hashFieldCount = 4
)

const (
	localPartLength   = 64
	domainLabelLength = 63
	atSignLength      = 1
	dotLength         = 1
)

func emailOfLength(length int) string {
	tailLength := length - localPartLength - atSignLength - 2*(domainLabelLength+dotLength)
	return strings.Repeat("a", localPartLength) + "@" +
		strings.Repeat("b", domainLabelLength) + "." +
		strings.Repeat("c", domainLabelLength) + "." +
		strings.Repeat("d", tailLength)
}

func postAccount(t *testing.T, instance *harness.Instance, email, password string) harness.Response {
	t.Helper()
	body := harness.JSONBody(t, map[string]string{"email": email, "password": password})
	return instance.Do(t, harness.Request{Method: http.MethodPost, Path: "/accounts", Body: body})
}

func TestSignUpNormalizesEmailAndSignsIn(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	var account struct {
		ID    int64  `json:"id"`
		Email string `json:"email"`
	}
	postAccount(t, instance, anaEmailAsSent, anaPassword).RequireStatus(t, http.StatusCreated).Decode(t, &account)
	if account.ID <= 0 {
		t.Errorf("id %d, want a positive id", account.ID)
	}
	if account.Email != anaEmail {
		t.Errorf("email %q, want %q", account.Email, anaEmail)
	}
	signIn := instance.SignIn(t, anaEmail, anaPassword)
	if signIn == "" {
		t.Errorf("sign in with the normalized email returned no token")
	}
}

func TestSignUpStoresPasswordAsHash(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	postAccount(t, instance, anaEmail, anaPassword).RequireStatus(t, http.StatusCreated)
	hash := instance.PasswordHashOf(t, anaEmail)
	if !strings.HasPrefix(hash, hashPrefix) {
		t.Errorf("password_hash %q does not start with %q", hash, hashPrefix)
	}
	if parts := strings.Split(hash, "$"); len(parts) != hashFieldCount {
		t.Errorf("password_hash has %d parts, want %d", len(parts), hashFieldCount)
	}
	if strings.Contains(hash, anaPassword) {
		t.Errorf("password_hash contains the password")
	}
}

func TestSignUpAcceptsPasswordLengthBounds(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	rows := []struct {
		name     string
		password string
	}{
		{name: "12 ASCII characters", password: strings.Repeat("a", 12)},
		{name: "128 ASCII characters", password: strings.Repeat("a", 128)},
		{name: "12 multibyte characters", password: strings.Repeat("é", 12)},
	}
	for index, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			email := fmt.Sprintf("accept-%d@example.test", index)
			postAccount(t, instance, email, row.password).RequireStatus(t, http.StatusCreated)
		})
	}
}

func TestSignUpAcceptsEmailOf254Characters(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	email := emailOfLength(254)
	postAccount(t, instance, email, anaPassword).RequireStatus(t, http.StatusCreated)
}
