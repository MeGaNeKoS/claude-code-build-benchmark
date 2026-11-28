package rest

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"roombooking/services/accounts"
)

const (
	changeStart          = "2026-12-01T10:00:00+02:00"
	changeLater          = "2026-12-01T11:00:00+02:00"
	changeOffHour        = "2026-12-01T11:30:00+02:00"
	changeTooFarAhead    = "2026-12-30T00:00:00+02:00"
	changeClosedHour     = "2026-11-30T19:00:00+02:00"
	changeStartedHour    = "2026-11-30T10:00:00+02:00"
	changeBookingCreated = "2026-11-29T14:00:00+02:00"
	cancelSuffix         = "/cancel"
	rescheduleSuffix     = "/reschedule"
	unknownBookingID     = "no-such-booking"
	unknownRoomID        = "no-such-room"
	stateConfirmed       = "confirmed"
	stateCancelled       = "cancelled"
)

type changeFixture struct {
	rig        roomsRig
	now        time.Time
	member     accounts.Token
	other      accounts.Token
	roomA      string
	roomB      string
	roomFull   string
	roomClosed string
	bookingID  string
}

func newChangeFixture(t *testing.T) *changeFixture {
	t.Helper()
	fixture := &changeFixture{now: testStart}
	fixture.rig = newRoomsRigAt(t, roomZone, func() time.Time { return fixture.now })
	admin := fixture.rig.adminToken(t)
	fixture.roomA = createdRoomID(t, fixture.rig, admin, "Meeting", 2, roomHoursEveryDay)
	fixture.roomB = createdRoomID(t, fixture.rig, admin, "Lab", 2, roomHoursEveryDay)
	fixture.roomFull = createdRoomID(t, fixture.rig, admin, "Full", 1, roomHoursEveryDay)
	fixture.roomClosed = createdRoomID(t, fixture.rig, admin, "Closed", 2, roomHoursMonday)
	fixture.member = fixture.rig.memberToken(t)
	fixture.other = memberWithEmail(t, fixture.rig, secondMemberEmail)
	mustBook(t, fixture.rig, fixture.other, fixture.roomFull, changeLater)
	fixture.bookingID = mustBook(t, fixture.rig, fixture.member, fixture.roomA, changeStart)["id"].(string)
	return fixture
}

func (f *changeFixture) listedBooking(t *testing.T) map[string]any {
	t.Helper()
	listed := listedBookings(t, f.rig, f.member)
	if len(listed) != 1 {
		t.Fatalf("member bookings = %v, want the one booking", listed)
	}
	return listed[0]
}

type expectedBooking struct {
	roomID string
	start  string
	state  string
}

func assertListedBooking(t *testing.T, f *changeFixture, want expectedBooking) {
	t.Helper()
	listed := f.listedBooking(t)
	if listed["room_id"] != want.roomID || listed["start"] != want.start || listed["state"] != want.state {
		t.Fatalf("listed booking = %v, want room %s, start %s, state %s", listed, want.roomID, want.start, want.state)
	}
}

type expectedRefusal struct {
	status int
	code   string
	fields []string
}

func assertRefusal(t *testing.T, recorder *httptest.ResponseRecorder, want expectedRefusal) {
	t.Helper()
	if recorder.Code != want.status {
		t.Fatalf("status = %d, want %d, body %s", recorder.Code, want.status, recorder.Body.String())
	}
	problem := decodeProblem(t, recorder.Body)
	if problem.Code != want.code {
		t.Fatalf("code = %q, want %q", problem.Code, want.code)
	}
	if got := fieldProblemList(problem.Errors); strings.Join(got, ",") != strings.Join(want.fields, ",") {
		t.Fatalf("errors = %v, want %v", got, want.fields)
	}
}

func cancelRecorder(handler http.Handler, token accounts.Token, bookingID string) *httptest.ResponseRecorder {
	return authorizedRequest(handler, http.MethodPost, bookingsPath+"/"+bookingID+cancelSuffix, token, "")
}

func rescheduleRecorder(handler http.Handler, token accounts.Token, bookingID, body string) *httptest.ResponseRecorder {
	return authorizedRequest(handler, http.MethodPost, bookingsPath+"/"+bookingID+rescheduleSuffix, token, body)
}

func advanceClock(to time.Time) func(*testing.T, *changeFixture) {
	return func(_ *testing.T, f *changeFixture) {
		f.now = to
	}
}

func cancelOwnBooking(t *testing.T, f *changeFixture) {
	t.Helper()
	recorder := cancelRecorder(f.rig.handler, f.member, f.bookingID)
	if recorder.Code != http.StatusOK {
		t.Fatalf("setup cancel status = %d, body %s", recorder.Code, recorder.Body.String())
	}
}
