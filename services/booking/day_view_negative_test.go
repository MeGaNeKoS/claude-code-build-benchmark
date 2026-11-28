package booking

import (
	"context"
	"errors"
	"strings"
	"testing"

	"roombooking/services/accounts"
)

func TestDayViewRefusesUnknownRoom(t *testing.T) {
	member := accounts.Caller{ID: "account-1", Role: accounts.RoleMember}
	service := rigWithEmails(dayViewStore(), &fakeEmails{}, mustParseInstant(t, "2026-05-31T12:00:00Z"))

	_, err := service.DayView(context.Background(), member, "room-9", mustLocalDate(t, "2026-06-01"))
	if !errors.Is(err, ErrRoomNotFound) {
		t.Fatalf("DayView error = %v, want ErrRoomNotFound", err)
	}
}

func TestAdminDayViewReturnsDirectoryError(t *testing.T) {
	admin := accounts.Caller{ID: "admin-1", Role: accounts.RoleAdmin}
	directoryDown := errors.New("directory down")
	service := rigWithEmails(dayViewStore(), &fakeEmails{err: directoryDown}, mustParseInstant(t, "2026-05-31T12:00:00Z"))

	slots, err := service.DayView(context.Background(), admin, "room-1", mustLocalDate(t, "2026-06-01"))
	if !errors.Is(err, directoryDown) {
		t.Fatalf("DayView error = %v, want the directory error", err)
	}
	if slots != nil {
		t.Fatalf("DayView returned slots %+v with the error", slots)
	}
}

func TestAdminDayViewNamesBookingWhoseEmailIsMissing(t *testing.T) {
	admin := accounts.Caller{ID: "admin-1", Role: accounts.RoleAdmin}
	emails := &fakeEmails{emails: map[accounts.AccountID]accounts.Email{"account-1": "ann@example.test"}}
	service := rigWithEmails(dayViewStore(), emails, mustParseInstant(t, "2026-05-31T12:00:00Z"))

	slots, err := service.DayView(context.Background(), admin, "room-1", mustLocalDate(t, "2026-06-01"))
	if err == nil || !strings.Contains(err.Error(), "b-2") {
		t.Fatalf("DayView error = %v, want an error naming booking b-2", err)
	}
	if slots != nil {
		t.Fatalf("DayView returned slots %+v with the error", slots)
	}
}
