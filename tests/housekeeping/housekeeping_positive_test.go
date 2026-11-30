package housekeeping_test

import (
	"net/http"
	"testing"
	"time"

	"roombooking/tests/harness"
)

func TestStartupRunExpiresStartedWaitingEntries(t *testing.T) {
	fixture := newStartedWaitingFixture(t)
	instance := fixture.instance
	instance.StartHousekeeping(t)

	summaries := instance.WaitForRunSummaries(t, 1)
	if got := summaries[0].ExpiredEntries; got != 1 {
		t.Fatalf("expired_entries %d, want 1", got)
	}
	instance.WaitForTimerRequests(t, 1)

	started := instance.WaitlistRowsAt(t, fixture.hall, mustParseInstant(t, tuesdayTenSlot))
	if len(started) != 1 || started[0].Status != statusExpired {
		t.Fatalf("10:00 entries %+v, want one expired", started)
	}
	if started[0].EndedAt == nil || *started[0].EndedAt != instance.Clock.Now().Unix() {
		t.Fatalf("10:00 ended_at %v, want the clock %d", started[0].EndedAt, instance.Clock.Now().Unix())
	}

	upcoming := instance.WaitlistRowsAt(t, fixture.hall, mustParseInstant(t, tuesdayElevenSlot))
	if len(upcoming) != 1 || upcoming[0].Status != statusWaiting || upcoming[0].EndedAt != nil {
		t.Fatalf("11:00 entries %+v, want one waiting without ended_at", upcoming)
	}

	listed := myEntries(t, instance, fixture.alice)
	if len(listed) != 1 || listed[0].Status != statusWaiting {
		t.Fatalf("my waitlist %+v, want the 11:00 entry waiting", listed)
	}
	if !mustParseInstant(t, listed[0].SlotStart).Equal(mustParseInstant(t, tuesdayElevenSlot)) {
		t.Fatalf("my waitlist slot %s, want %s", listed[0].SlotStart, tuesdayElevenSlot)
	}
}

func TestSecondRunAtNextBoundaryExpiresTheNewlyStartedEntry(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName)
	bob := signedInMember(t, instance, bobEmail)
	alice := signedInMember(t, instance, aliceEmail)
	bookSlot(t, instance, bob, hall, mondayNineSlot)
	joinSlot(t, instance, alice, hall, mondayNineSlot)
	instance.StartHousekeeping(t)

	if durations := instance.WaitForTimerRequests(t, 1); durations[0] != boundaryInterval {
		t.Fatalf("first wait %v, want %v", durations[0], boundaryInterval)
	}
	instance.Clock.Advance(boundaryInterval)
	instance.Clock.FireTimer(0)

	summaries := instance.WaitForRunSummaries(t, 2)
	if got := summaries[1].ExpiredEntries; got != 1 {
		t.Fatalf("second run expired_entries %d, want 1", got)
	}
	rows := instance.WaitlistRowsAt(t, hall, mustParseInstant(t, mondayNineSlot))
	if len(rows) != 1 || rows[0].Status != statusExpired || rows[0].EndedAt == nil {
		t.Fatalf("09:00 entries %+v, want the waiting entry expired", rows)
	}
	if durations := instance.WaitForTimerRequests(t, 2); durations[1] != boundaryInterval {
		t.Fatalf("second wait %v, want %v", durations[1], boundaryInterval)
	}
}

func TestExpiredSessionsAreDeleted(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	firstToken := signedInMember(t, instance, aliceEmail)
	instance.Clock.Advance(boundaryInterval)
	secondToken := signedInMember(t, instance, bobEmail)
	advanceClockTo(t, instance, tuesdayEightSlot)
	instance.StartHousekeeping(t)

	summaries := instance.WaitForRunSummaries(t, 1)
	if got := summaries[0].DeletedSessions; got != 1 {
		t.Fatalf("deleted_sessions %d, want 1", got)
	}
	if instance.SessionExists(t, firstToken) {
		t.Fatalf("session of the first sign in still exists after its 24 hours")
	}
	if !instance.SessionExists(t, secondToken) {
		t.Fatalf("session of the second sign in was deleted before it expired")
	}
	instance.MyBookings(t, firstToken).RequireStatus(t, http.StatusUnauthorized)
	instance.MyBookings(t, secondToken).RequireStatus(t, http.StatusOK)
}

func TestStaleSignInFailuresAreDeleted(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	instance.SignUp(t, aliceEmail, memberPassword)
	instance.SignUp(t, bobEmail, memberPassword)
	for range aliceFailuresBeforeWindow {
		attemptSignIn(t, instance, aliceEmail, wrongPassword).RequireProblem(t, http.StatusUnauthorized, invalidCredentials)
	}
	instance.Clock.Advance(failureSpacing)
	for range bobFailuresAfterSpacing {
		attemptSignIn(t, instance, bobEmail, wrongPassword).RequireProblem(t, http.StatusUnauthorized, invalidCredentials)
	}
	instance.Clock.Advance(failureWindow - failureSpacing)
	instance.StartHousekeeping(t)

	summaries := instance.WaitForRunSummaries(t, 1)
	if got := summaries[0].DeletedFailures; got != 3 {
		t.Fatalf("deleted_failures %d, want 3", got)
	}
	if got := instance.SignInFailureCount(t, aliceEmail); got != 0 {
		t.Fatalf("alice failure rows %d, want 0", got)
	}
	if got := instance.SignInFailureCount(t, bobEmail); got != bobFailuresAfterSpacing {
		t.Fatalf("bob failure rows %d, want %d", got, bobFailuresAfterSpacing)
	}

	for range maxFailedSignIns {
		attemptSignIn(t, instance, aliceEmail, wrongPassword).RequireProblem(t, http.StatusUnauthorized, invalidCredentials)
	}
	attemptSignIn(t, instance, aliceEmail, wrongPassword).RequireProblem(t, http.StatusTooManyRequests, signInLockedCode)

	for range bobFailuresLeftBeforeLimit {
		attemptSignIn(t, instance, bobEmail, wrongPassword).RequireProblem(t, http.StatusUnauthorized, invalidCredentials)
	}
	attemptSignIn(t, instance, bobEmail, wrongPassword).RequireProblem(t, http.StatusTooManyRequests, signInLockedCode)
}

func TestWaitAsksForTheNextLocalHour(t *testing.T) {
	boundaryRows := []struct {
		name     string
		start    string
		wantWait time.Duration
	}{
		{name: "on the hour asks a full hour", start: "2027-01-04T08:00:00+01:00", wantWait: time.Hour},
		{name: "twenty minutes in asks the rest of the hour", start: "2027-01-04T08:20:30+01:00", wantWait: 39*time.Minute + 30*time.Second},
		{name: "spring forward asks thirty minutes", start: "2027-03-28T01:30:00+01:00", wantWait: 30 * time.Minute},
		{name: "autumn repeated hour from summer time asks thirty minutes", start: "2027-10-31T02:30:00+02:00", wantWait: 30 * time.Minute},
		{name: "autumn repeated hour from winter time asks thirty minutes", start: "2027-10-31T02:30:00+01:00", wantWait: 30 * time.Minute},
	}
	for _, row := range boundaryRows {
		t.Run(row.name, func(t *testing.T) {
			instance := harness.Start(t, harness.Options{})
			advanceClockTo(t, instance, row.start)
			instance.StartHousekeeping(t)

			durations := instance.WaitForTimerRequests(t, 1)
			if durations[0] != row.wantWait {
				t.Fatalf("wait from %s %v, want %v", row.start, durations[0], row.wantWait)
			}
		})
	}
}

func TestCancelStopsTheJob(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	run := instance.StartHousekeeping(t)
	instance.WaitForRunSummaries(t, 1)
	instance.WaitForTimerRequests(t, 1)

	run.Stop(t)

	if got := instance.LogMessageCount(t, "housekeeping job stopped"); got != 1 {
		t.Fatalf("job stopped lines %d, want 1", got)
	}
	if got := len(instance.RunSummaries(t)); got != 1 {
		t.Fatalf("run lines %d after stop, want the startup run only", got)
	}
}
