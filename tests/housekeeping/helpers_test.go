package housekeeping_test

import (
	"net/http"
	"testing"
	"time"

	"roombooking/tests/harness"
)

const (
	memberPassword             = "correct-horse-battery-staple"
	wrongPassword              = "wrong-horse-battery-staple"
	aliceEmail                 = "alice@example.test"
	bobEmail                   = "bob@example.test"
	carolEmail                 = "carol@example.test"
	daveEmail                  = "dave@example.test"
	hallName                   = "Hall"
	shopName                   = "Shop"
	roomCapacity               = 1
	officeOpenHour             = 8
	officeCloseHour            = 18
	mondayNineSlot             = "2027-01-04T09:00:00+01:00"
	tuesdayTenSlot             = "2027-01-05T10:00:00+01:00"
	tuesdayElevenSlot          = "2027-01-05T11:00:00+01:00"
	sessionLifetime            = 24 * time.Hour
	failureSpacing             = 10 * time.Minute
	failureWindow              = 15 * time.Minute
	maxFailedSignIns           = 5
	aliceFailuresBeforeWindow  = 3
	bobFailuresAfterSpacing    = 2
	bobFailuresLeftBeforeLimit = maxFailedSignIns - bobFailuresAfterSpacing
	boundaryInterval           = time.Hour
	tuesdayEightSlot           = "2027-01-05T08:00:00+01:00"
	statusWaiting              = "waiting"
	statusExpired              = "expired"
	statusPromoted             = "promoted"
	statusSkipped              = "skipped"
	invalidCredentials         = "invalid_credentials"
	signInLockedCode           = "sign_in_locked"
	sessionsPath               = "/sessions"
)

type waitlistEntry struct {
	SlotStart string `json:"slot_start"`
	Status    string `json:"status"`
}

type myWaitlistView struct {
	Entries []waitlistEntry `json:"entries"`
}

type roomView struct {
	ID int64 `json:"id"`
}

type bookingRef struct {
	ID int64 `json:"id"`
}

type waitingFixture struct {
	instance *harness.Instance
	hall     int64
	alice    string
}

func officeHours() map[string]any {
	day := map[string]int{"open": officeOpenHour, "close": officeCloseHour}
	return map[string]any{"monday": day, "tuesday": day, "wednesday": day, "thursday": day, "friday": day}
}

func signedInMember(t *testing.T, instance *harness.Instance, email string) string {
	t.Helper()
	instance.SignUp(t, email, memberPassword)
	return instance.SignIn(t, email, memberPassword)
}

func signInAgain(t *testing.T, instance *harness.Instance, email string) string {
	t.Helper()
	return instance.SignIn(t, email, memberPassword)
}

func createRoom(t *testing.T, instance *harness.Instance, name string) int64 {
	t.Helper()
	var room roomView
	instance.CreateRoom(t, instance.AdminToken(t), harness.RoomBody(t, name, roomCapacity, officeHours())).RequireStatus(t, http.StatusCreated).Decode(t, &room)
	return room.ID
}

func bookSlot(t *testing.T, instance *harness.Instance, token string, roomID int64, slotStart string) bookingRef {
	t.Helper()
	var booking bookingRef
	instance.Book(t, token, roomID, slotStart).RequireStatus(t, http.StatusCreated).Decode(t, &booking)
	return booking
}

func joinSlot(t *testing.T, instance *harness.Instance, token string, roomID int64, slotStart string) {
	t.Helper()
	instance.JoinWaitlist(t, token, roomID, slotStart).RequireStatus(t, http.StatusCreated)
}

func myEntries(t *testing.T, instance *harness.Instance, token string) []waitlistEntry {
	t.Helper()
	var mine myWaitlistView
	instance.MyWaitlist(t, token).RequireStatus(t, http.StatusOK).Decode(t, &mine)
	return mine.Entries
}

func attemptSignIn(t *testing.T, instance *harness.Instance, email string, password string) harness.Response {
	t.Helper()
	body := harness.JSONBody(t, map[string]string{"email": email, "password": password})
	return instance.Do(t, harness.Request{Method: http.MethodPost, Path: sessionsPath, Body: body})
}

func advanceClockTo(t *testing.T, instance *harness.Instance, raw string) {
	t.Helper()
	target := mustParseInstant(t, raw)
	instance.Clock.Advance(target.Sub(instance.Clock.Now()))
}

func mustParseInstant(t *testing.T, raw string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		t.Fatalf("parse %q: %v", raw, err)
	}
	return parsed
}

func newStartedWaitingFixture(t *testing.T) waitingFixture {
	t.Helper()
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName)
	createRoom(t, instance, shopName)
	bob := signedInMember(t, instance, bobEmail)
	alice := signedInMember(t, instance, aliceEmail)
	bookSlot(t, instance, bob, hall, tuesdayTenSlot)
	bookSlot(t, instance, bob, hall, tuesdayElevenSlot)
	joinSlot(t, instance, alice, hall, tuesdayTenSlot)
	joinSlot(t, instance, alice, hall, tuesdayElevenSlot)
	advanceClockTo(t, instance, tuesdayTenSlot)
	alice = signInAgain(t, instance, aliceEmail)
	return waitingFixture{instance: instance, hall: hall, alice: alice}
}
