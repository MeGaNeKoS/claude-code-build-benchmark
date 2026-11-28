package rest

import (
	"net/http"
	"testing"
	"time"
)

func TestCancelBookingRefusesWithStatusAndCode(t *testing.T) {
	rows := []struct {
		label          string
		prepare        func(t *testing.T, f *changeFixture)
		anonymous      bool
		byOther        bool
		unknownBooking bool
		want           expectedRefusal
		wantState      string
	}{
		{
			label:     "booking already started",
			prepare:   advanceClock(time.Date(2026, 12, 1, 10, 0, 0, 0, roomZone)),
			want:      expectedRefusal{status: http.StatusUnprocessableEntity, code: "slot_started"},
			wantState: stateConfirmed,
		},
		{
			label:     "booking already cancelled",
			prepare:   cancelOwnBooking,
			want:      expectedRefusal{status: http.StatusConflict, code: "booking_cancelled"},
			wantState: stateCancelled,
		},
		{
			label:     "another account's booking",
			byOther:   true,
			want:      expectedRefusal{status: http.StatusNotFound, code: "booking_not_found"},
			wantState: stateConfirmed,
		},
		{
			label:          "unknown booking",
			unknownBooking: true,
			want:           expectedRefusal{status: http.StatusNotFound, code: "booking_not_found"},
			wantState:      stateConfirmed,
		},
		{
			label:     "no token",
			anonymous: true,
			want:      expectedRefusal{status: http.StatusUnauthorized, code: "authorization_required"},
			wantState: stateConfirmed,
		},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			fixture := newChangeFixture(t)
			if row.prepare != nil {
				row.prepare(t, fixture)
			}
			token := fixture.member
			if row.byOther {
				token = fixture.other
			}
			if row.anonymous {
				token = ""
			}
			bookingID := fixture.bookingID
			if row.unknownBooking {
				bookingID = unknownBookingID
			}

			assertRefusal(t, cancelRecorder(fixture.rig.handler, token, bookingID), row.want)
			assertListedBooking(t, fixture, expectedBooking{roomID: fixture.roomA, start: changeStart, state: row.wantState})
		})
	}
}

func TestRescheduleBookingRefusesAndLeavesBookingUnchanged(t *testing.T) {
	rows := []struct {
		label          string
		prepare        func(t *testing.T, f *changeFixture)
		byOther        bool
		unknownBooking bool
		body           func(f *changeFixture) string
		want           expectedRefusal
		wantState      string
	}{
		{
			label:     "same room and start",
			body:      func(f *changeFixture) string { return bookingBody(f.roomA, changeStart) },
			want:      expectedRefusal{status: http.StatusUnprocessableEntity, code: "reschedule_unchanged"},
			wantState: stateConfirmed,
		},
		{
			label:     "target room full",
			body:      func(f *changeFixture) string { return bookingBody(f.roomFull, changeLater) },
			want:      expectedRefusal{status: http.StatusConflict, code: "slot_full"},
			wantState: stateConfirmed,
		},
		{
			label:     "another account's booking",
			byOther:   true,
			body:      func(f *changeFixture) string { return bookingBody(f.roomB, changeLater) },
			want:      expectedRefusal{status: http.StatusNotFound, code: "booking_not_found"},
			wantState: stateConfirmed,
		},
		{
			label:          "unknown booking",
			unknownBooking: true,
			body:           func(f *changeFixture) string { return bookingBody(f.roomB, changeLater) },
			want:           expectedRefusal{status: http.StatusNotFound, code: "booking_not_found"},
			wantState:      stateConfirmed,
		},
		{
			label:     "booking already cancelled",
			prepare:   cancelOwnBooking,
			body:      func(f *changeFixture) string { return bookingBody(f.roomB, changeLater) },
			want:      expectedRefusal{status: http.StatusConflict, code: "booking_cancelled"},
			wantState: stateCancelled,
		},
		{
			label:     "booking already started",
			prepare:   advanceClock(time.Date(2026, 12, 1, 10, 0, 0, 0, roomZone)),
			body:      func(f *changeFixture) string { return bookingBody(f.roomB, changeLater) },
			want:      expectedRefusal{status: http.StatusUnprocessableEntity, code: "slot_started"},
			wantState: stateConfirmed,
		},
		{
			label:     "unknown target room",
			body:      func(*changeFixture) string { return bookingBody(unknownRoomID, changeLater) },
			want:      expectedRefusal{status: http.StatusNotFound, code: "room_not_found"},
			wantState: stateConfirmed,
		},
		{
			label:     "target off the hour",
			body:      func(f *changeFixture) string { return bookingBody(f.roomB, changeOffHour) },
			want:      expectedRefusal{status: http.StatusUnprocessableEntity, code: "slot_not_on_hour"},
			wantState: stateConfirmed,
		},
		{
			label:     "target outside opening hours",
			body:      func(f *changeFixture) string { return bookingBody(f.roomClosed, changeClosedHour) },
			want:      expectedRefusal{status: http.StatusUnprocessableEntity, code: "slot_closed"},
			wantState: stateConfirmed,
		},
		{
			label:     "target already started",
			prepare:   advanceClock(time.Date(2026, 11, 30, 12, 0, 0, 0, roomZone)),
			body:      func(f *changeFixture) string { return bookingBody(f.roomB, changeStartedHour) },
			want:      expectedRefusal{status: http.StatusUnprocessableEntity, code: "slot_started"},
			wantState: stateConfirmed,
		},
		{
			label:     "target too far ahead",
			body:      func(f *changeFixture) string { return bookingBody(f.roomB, changeTooFarAhead) },
			want:      expectedRefusal{status: http.StatusUnprocessableEntity, code: "slot_too_far_ahead"},
			wantState: stateConfirmed,
		},
		{
			label:     "start without an offset",
			body:      func(f *changeFixture) string { return `{"room_id":"` + f.roomB + `","start":"2026-12-01T11:00:00"}` },
			want:      expectedRefusal{status: http.StatusUnprocessableEntity, code: "validation_failed", fields: []string{"start:invalid_instant"}},
			wantState: stateConfirmed,
		},
		{
			label:     "room_id absent",
			body:      func(*changeFixture) string { return `{"start":"` + changeLater + `"}` },
			want:      expectedRefusal{status: http.StatusUnprocessableEntity, code: "validation_failed", fields: []string{"room_id:required"}},
			wantState: stateConfirmed,
		},
		{
			label:     "body is not JSON",
			body:      func(*changeFixture) string { return "room_id=x" },
			want:      expectedRefusal{status: http.StatusBadRequest, code: "request_invalid"},
			wantState: stateConfirmed,
		},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			fixture := newChangeFixture(t)
			if row.prepare != nil {
				row.prepare(t, fixture)
			}
			token := fixture.member
			if row.byOther {
				token = fixture.other
			}
			bookingID := fixture.bookingID
			if row.unknownBooking {
				bookingID = unknownBookingID
			}

			recorder := rescheduleRecorder(fixture.rig.handler, token, bookingID, row.body(fixture))
			assertRefusal(t, recorder, row.want)
			assertListedBooking(t, fixture, expectedBooking{roomID: fixture.roomA, start: changeStart, state: row.wantState})
		})
	}
}
