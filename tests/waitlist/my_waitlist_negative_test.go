package waitlist

import (
	"net/http"
	"testing"

	"roombooking/tests/testapp"
)

func TestOwnWaitlistNeedsAToken(t *testing.T) {
	t.Parallel()
	_, baseURL, _ := startedProgram(t, testapp.Options{})

	got := listOwnWaitlist(t, baseURL, "")

	requireProblem(t, got, http.StatusUnauthorized, authorizationCode)
}
