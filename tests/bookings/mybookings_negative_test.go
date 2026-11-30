package bookings_test

import (
	"net/http"
	"testing"

	"roombooking/tests/harness"
)

const (
	myBookingsAllowHeader = "GET, HEAD"
	myBookingsPath        = "/me/bookings"
)

func TestMyBookingsRequiresAToken(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	response := instance.Do(t, harness.Request{Method: http.MethodGet, Path: myBookingsPath})
	response.RequireProblem(t, http.StatusUnauthorized, unauthenticatedCode)
}

func TestPostOnMyBookingsIsNotAllowed(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	alice := signedInMember(t, instance, aliceEmail)
	response := instance.Do(t, harness.Request{Method: http.MethodPost, Path: myBookingsPath, Authorization: harness.Bearer(alice)})
	response.RequireProblem(t, http.StatusMethodNotAllowed, methodNotAllowedCode)
	if allow := response.Header.Get("Allow"); allow != myBookingsAllowHeader {
		t.Errorf("Allow %q, want %q", allow, myBookingsAllowHeader)
	}
}
