package waitlist_test

import (
	"net/http"
	"testing"

	"roombooking/tests/harness"
)

func TestMyWaitlistNeedsATokenAndGetOnly(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	alice := signedInMember(t, instance, aliceEmail)
	t.Run("no token", func(t *testing.T) {
		instance.Do(t, harness.Request{Method: http.MethodGet, Path: meWaitlistLiteral}).RequireProblem(t, http.StatusUnauthorized, unauthenticatedCode)
	})
	t.Run("POST /me/waitlist", func(t *testing.T) {
		response := instance.Do(t, harness.Request{Method: http.MethodPost, Path: meWaitlistLiteral, Authorization: harness.Bearer(alice)})
		response.RequireProblem(t, http.StatusMethodNotAllowed, methodNotAllowedCode)
		if allow := response.Header.Get("Allow"); allow != allowGetHead {
			t.Errorf("Allow %q, want %q", allow, allowGetHead)
		}
	})
}
