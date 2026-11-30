package service_test

import (
	"strings"
	"testing"
)

func TestRequestLogHoldsNoPasswordTokenOrQuery(t *testing.T) {
	requests := signInThenListBookings(t)
	logged := requests.instance.Logs.Text()
	secrets := []struct {
		name  string
		value string
	}{
		{name: "password", value: memberPassword},
		{name: "session token", value: requests.token},
		{name: "query string", value: "secret=q"},
	}
	for _, secret := range secrets {
		if strings.Contains(logged, secret.value) {
			t.Errorf("log holds the %s: %s", secret.name, logged)
		}
	}
}
