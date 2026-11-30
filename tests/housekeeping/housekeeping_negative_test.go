package housekeeping_test

import (
	"net/http"
	"reflect"
	"testing"

	"roombooking/tests/harness"
)

type tableSnapshot struct {
	waitlist [][]string
	sessions [][]string
	failures [][]string
}

func snapshotTables(t *testing.T, instance *harness.Instance) tableSnapshot {
	t.Helper()
	return tableSnapshot{
		waitlist: instance.WaitlistEntryRows(t),
		sessions: instance.SessionRows(t),
		failures: instance.SignInFailureRows(t),
	}
}

func TestPromotedAndSkippedEntriesStayEnded(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName)
	shop := createRoom(t, instance, shopName)
	bob := signedInMember(t, instance, bobEmail)
	carol := signedInMember(t, instance, carolEmail)
	dave := signedInMember(t, instance, daveEmail)
	holder := bookSlot(t, instance, bob, hall, tuesdayTenSlot)
	joinSlot(t, instance, carol, hall, tuesdayTenSlot)
	joinSlot(t, instance, dave, hall, tuesdayTenSlot)
	bookSlot(t, instance, carol, shop, tuesdayTenSlot)
	instance.CancelBooking(t, bob, holder.ID).RequireStatus(t, http.StatusOK)

	before := instance.WaitlistRowsAt(t, hall, mustParseInstant(t, tuesdayTenSlot))
	if len(before) != 2 || before[0].Status != statusSkipped || before[1].Status != statusPromoted {
		t.Fatalf("entries before the job %+v, want skipped then promoted", before)
	}

	advanceClockTo(t, instance, tuesdayTenSlot)
	instance.StartHousekeeping(t)

	summaries := instance.WaitForRunSummaries(t, 1)
	if got := summaries[0].ExpiredEntries; got != 0 {
		t.Fatalf("expired_entries %d, want 0", got)
	}
	after := instance.WaitlistRowsAt(t, hall, mustParseInstant(t, tuesdayTenSlot))
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("entries after the job %+v, want %+v", after, before)
	}
}

func TestRepeatedRunChangesNothing(t *testing.T) {
	fixture := newStartedWaitingFixture(t)
	instance := fixture.instance
	instance.StartHousekeeping(t)
	instance.WaitForRunSummaries(t, 1)
	instance.WaitForTimerRequests(t, 1)

	before := snapshotTables(t, instance)
	instance.Clock.FireTimer(0)

	summaries := instance.WaitForRunSummaries(t, 2)
	again := summaries[1]
	if again.ExpiredEntries != 0 || again.DeletedSessions != 0 || again.DeletedFailures != 0 {
		t.Fatalf("second run %+v, want all zero", again)
	}
	after := snapshotTables(t, instance)
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("tables after the repeated run %+v, want %+v", after, before)
	}
}
