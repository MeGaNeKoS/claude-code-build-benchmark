package waitlist

import (
	"context"
	"net/http"
	"strconv"
	"testing"
	"time"

	"roombooking/infrastructure/sqlite"
	"roombooking/tests/testapp"
)

const tomorrow = "2026-01-02"

func editRoom(t testing.TB, baseURL, admin string, roomID int64, name string, capacity int) reply {
	t.Helper()
	body := marshal(t, map[string]any{"name": name, "capacity": capacity, "opening_hours": hoursEveryDay(openHour, closeHour)})
	return send(t, http.MethodPut, baseURL+roomsPath+"/"+strconv.FormatInt(roomID, 10), admin, body)
}

func slotUnix(t testing.TB, start string) int64 {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, start)
	if err != nil {
		t.Fatalf("parse slot %s: %v", start, err)
	}
	return parsed.Unix()
}

func countRows(t testing.TB, program *testapp.Program, statement string, args ...any) int {
	t.Helper()
	database, err := sqlite.Open(context.Background(), program.DatabasePath)
	if err != nil {
		t.Fatalf("open database %s: %v", program.DatabasePath, err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	}()
	var count int
	if err := database.QueryRowContext(context.Background(), statement, args...).Scan(&count); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	return count
}

func TestCapacityIncreasePromotesWaitersInLineOrderInEverySlot(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startedProgram(t, testapp.Options{})
	roomID := createRoom(t, baseURL, admin, "Growing", 1, hoursEveryDay(openHour, closeHour))
	slots := []string{slotStart, laterSlotStart}
	waiters := make([][]string, len(slots))
	for slotIndex, start := range slots {
		fillSeat(t, baseURL, roomID, start, "holder-"+strconv.Itoa(slotIndex)+"@example.com")
		for index := range 3 {
			token := testapp.MemberToken(t, baseURL, "waiter-"+strconv.Itoa(slotIndex)+"-"+strconv.Itoa(index)+"@example.com")
			waiters[slotIndex] = append(waiters[slotIndex], token)
			if got := joinWaitlistFor(t, baseURL, token, roomID, start); got.status != http.StatusCreated {
				t.Fatalf("join slot %d waiter %d: status = %d, want %d; body %s", slotIndex, index, got.status, http.StatusCreated, got.body)
			}
		}
	}

	if got := editRoom(t, baseURL, admin, roomID, "Growing", 3); got.status != http.StatusOK {
		t.Fatalf("edit: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}

	for slotIndex, start := range slots {
		for index, token := range waiters[slotIndex] {
			promoted := index < 2
			if promoted && promotedBooking(t, baseURL, token, roomID, start).Status != "confirmed" {
				t.Errorf("slot %d waiter %d: booking not confirmed", slotIndex, index)
			}
			if !promoted && !stillWaiting(t, baseURL, token, roomID, start) {
				t.Errorf("slot %d waiter %d: no longer waiting, want still waiting", slotIndex, index)
			}
		}
		if taken := takenAt(t, baseURL, waiters[slotIndex][0], roomID, tomorrow, start); taken != 3 {
			t.Errorf("slot %d seats taken = %d, want 3", slotIndex, taken)
		}
	}
}

func TestCapacityIncreaseSkipsAndDropsWaiterHoldingThatHourElsewhere(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startedProgram(t, testapp.Options{})
	front := createRoom(t, baseURL, admin, "Front", 1, hoursEveryDay(openHour, closeHour))
	back := createRoom(t, baseURL, admin, "Back", 2, hoursEveryDay(openHour, closeHour))
	fillSeat(t, baseURL, front, slotStart, holderEmail)
	skipped := testapp.MemberToken(t, baseURL, "skipped@example.com")
	if got := joinWaitlistFor(t, baseURL, skipped, front, slotStart); got.status != http.StatusCreated {
		t.Fatalf("skipped join: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}
	elsewhereID := bookingOf(t, baseURL, skipped, back, slotStart)
	next := testapp.MemberToken(t, baseURL, "next@example.com")
	if got := joinWaitlistFor(t, baseURL, next, front, slotStart); got.status != http.StatusCreated {
		t.Fatalf("next join: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}
	last := testapp.MemberToken(t, baseURL, "last@example.com")
	if got := joinWaitlistFor(t, baseURL, last, front, slotStart); got.status != http.StatusCreated {
		t.Fatalf("last join: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}

	if got := editRoom(t, baseURL, admin, front, "Front", 2); got.status != http.StatusOK {
		t.Fatalf("edit: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}

	if promoted := promotedBooking(t, baseURL, next, front, slotStart); promoted.Status != "confirmed" {
		t.Errorf("next waiter status = %q, want confirmed", promoted.Status)
	}
	if stillWaiting(t, baseURL, skipped, front, slotStart) {
		t.Errorf("skipped waiter's entry was not dropped")
	}
	if kept := promotedBooking(t, baseURL, skipped, back, slotStart); kept.ID != elsewhereID || kept.Status != "confirmed" {
		t.Errorf("skipped waiter's other booking = %+v, want confirmed booking %d", kept, elsewhereID)
	}
	if !stillWaiting(t, baseURL, last, front, slotStart) {
		t.Errorf("last waiter no longer waits after one seat was given out")
	}
}

func TestCapacityIncreaseLeavesStartedSlotWaitersAlone(t *testing.T) {
	t.Parallel()
	program, baseURL, admin := startedProgram(t, testapp.Options{})
	roomID := createRoom(t, baseURL, admin, "Started", 1, hoursEveryDay(openHour, closeHour))
	fillSeat(t, baseURL, roomID, slotStart, holderEmail)
	waiter := testapp.MemberToken(t, baseURL, "waiter@example.com")
	if got := joinWaitlistFor(t, baseURL, waiter, roomID, slotStart); got.status != http.StatusCreated {
		t.Fatalf("join: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}
	program.Clock.Set(time.Date(2026, time.January, 2, 10, 30, 0, 0, time.UTC))
	lateAdmin := testapp.AdminToken(t, baseURL)

	if got := editRoom(t, baseURL, lateAdmin, roomID, "Started", 2); got.status != http.StatusOK {
		t.Fatalf("edit: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}

	const waitingRows = `SELECT COUNT(*) FROM waitlist_entries WHERE room_id = ? AND slot_start = ?`
	if rows := countRows(t, program, waitingRows, roomID, slotUnix(t, slotStart)); rows != 1 {
		t.Errorf("waitlist rows for the started slot = %d, want 1", rows)
	}
	const confirmedRows = `SELECT COUNT(*) FROM bookings WHERE room_id = ? AND slot_start = ? AND status = 'confirmed'`
	if bookings := countRows(t, program, confirmedRows, roomID, slotUnix(t, slotStart)); bookings != 1 {
		t.Errorf("confirmed bookings for the started slot = %d, want 1", bookings)
	}
}

func TestEditThatKeepsCapacityPromotesNobody(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startedProgram(t, testapp.Options{})
	roomID := createRoom(t, baseURL, admin, "Steady", 2, hoursEveryDay(openHour, closeHour))
	fillSeat(t, baseURL, roomID, slotStart, "first@example.com")
	fillSeat(t, baseURL, roomID, slotStart, "second@example.com")
	waiter := testapp.MemberToken(t, baseURL, "waiter@example.com")
	if got := joinWaitlistFor(t, baseURL, waiter, roomID, slotStart); got.status != http.StatusCreated {
		t.Fatalf("join: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}

	if got := editRoom(t, baseURL, admin, roomID, "Renamed", 2); got.status != http.StatusOK {
		t.Fatalf("rename: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}

	if !stillWaiting(t, baseURL, waiter, roomID, slotStart) {
		t.Errorf("waiter no longer waits after a name-only edit")
	}
	if taken := takenAt(t, baseURL, waiter, roomID, tomorrow, slotStart); taken != 2 {
		t.Errorf("seats taken = %d, want 2", taken)
	}
}
