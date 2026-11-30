package export_test

import (
	"fmt"
	"mime"
	"net/http"
	"reflect"
	"strconv"
	"testing"
	"time"

	"roombooking/tests/harness"
)

func TestExportHeadersAndContents(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	atrium := createRoom(t, instance, atriumName, pairedRoomCapacity, officeHours())
	board := createRoom(t, instance, boardName, pairedRoomCapacity, officeHours())
	alice := signedInMember(t, instance, "alice@example.test")
	bob := signedInMember(t, instance, "bob@example.test")
	carol := signedInMember(t, instance, "carol@example.test")
	dave := signedInMember(t, instance, "dave@example.test")
	wendy := signedInMember(t, instance, "wendy@example.test")
	aliceBooking := bookSlot(t, instance, alice, atrium, tuesdayTenSlot)
	bobBooking := bookSlot(t, instance, bob, board, tuesdayNineSlot)
	carolBooking := bookSlot(t, instance, carol, atrium, tuesdayElevenSlot)
	instance.Clock.Advance(5 * time.Minute)
	instance.CancelBooking(t, carol, carolBooking).RequireStatus(t, http.StatusOK)
	daveBooking := bookSlot(t, instance, dave, board, tuesdayNineSlot)
	joinSlot(t, instance, wendy, board, tuesdayNineSlot)

	response := instance.ExportBookings(t, instance.AdminToken(t), rangeQuery(tuesdayDate, tuesdayDate))
	response.RequireStatus(t, http.StatusOK)
	if got := response.Header.Get("Content-Type"); got != exportContentType {
		t.Fatalf("Content-Type %q, want %q", got, exportContentType)
	}
	disposition, parameters, err := mime.ParseMediaType(response.Header.Get("Content-Disposition"))
	if err != nil {
		t.Errorf("Content-Disposition does not parse: %v", err)
	}
	if disposition != "attachment" {
		t.Errorf("disposition %q, want attachment", disposition)
	}
	if got := parameters["filename"]; got != "bookings-2027-01-05-2027-01-05.csv" {
		t.Errorf("filename %q, want bookings-2027-01-05-2027-01-05.csv", got)
	}
	records := harness.ReadCSV(t, response.Body)
	if !reflect.DeepEqual(records[0], exportHeader) {
		t.Fatalf("header record %v, want %v", records[0], exportHeader)
	}
	if got := len(records) - 1; got != 4 {
		t.Fatalf("booking records %d, want exactly 4: %v", got, records)
	}

	wantRecords := []struct {
		bookingID int64
		room      string
		slotStart string
		slotEnd   string
		email     string
		status    string
		createdAt string
		cancelled string
	}{
		{aliceBooking, atriumName, "2027-01-05T10:00:00+01:00", "2027-01-05T11:00:00+01:00", "alice@example.test", statusConfirmed, "2027-01-04T08:00:00+01:00", ""},
		{bobBooking, boardName, "2027-01-05T09:00:00+01:00", "2027-01-05T10:00:00+01:00", "bob@example.test", statusConfirmed, "2027-01-04T08:00:00+01:00", ""},
		{carolBooking, atriumName, "2027-01-05T11:00:00+01:00", "2027-01-05T12:00:00+01:00", "carol@example.test", statusCancelled, "2027-01-04T08:00:00+01:00", "2027-01-04T08:05:00+01:00"},
		{daveBooking, boardName, "2027-01-05T09:00:00+01:00", "2027-01-05T10:00:00+01:00", "dave@example.test", statusConfirmed, "2027-01-04T08:05:00+01:00", ""},
	}
	for _, want := range wantRecords {
		record := recordOf(t, records, want.bookingID)
		got := []string{record[roomColumn], record[slotStartColumn], record[slotEndColumn], record[emailColumn], record[statusColumn], record[createdAtColumn], record[cancelledAtColumn]}
		expected := []string{want.room, want.slotStart, want.slotEnd, want.email, want.status, want.createdAt, want.cancelled}
		if !reflect.DeepEqual(got, expected) {
			t.Fatalf("booking %d cells %v, want %v", want.bookingID, got, expected)
		}
	}
}

func TestExportOrdersBySlotThenRoomThenCreation(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	atrium := createRoom(t, instance, atriumName, crowdedRoomCapacity, officeHours())
	board := createRoom(t, instance, boardName, crowdedRoomCapacity, officeHours())
	alice := signedInMember(t, instance, "alice@example.test")
	bob := signedInMember(t, instance, "bob@example.test")
	carol := signedInMember(t, instance, "carol@example.test")
	dave := signedInMember(t, instance, "dave@example.test")
	boardNineByAlice := bookSlot(t, instance, alice, board, tuesdayNineSlot)
	atriumTenByBob := bookSlot(t, instance, bob, atrium, tuesdayTenSlot)
	instance.Clock.Advance(time.Minute)
	atriumTenByCarol := bookSlot(t, instance, carol, atrium, tuesdayTenSlot)
	atriumNineByDave := bookSlot(t, instance, dave, atrium, tuesdayNineSlot)

	records := exportDay(t, instance, tuesdayDate)
	gotOrder := make([]string, 0, len(records)-1)
	for _, record := range records[1:] {
		gotOrder = append(gotOrder, record[bookingIDColumn])
	}
	wantOrder := []string{
		strconv.FormatInt(atriumNineByDave, 10),
		strconv.FormatInt(boardNineByAlice, 10),
		strconv.FormatInt(atriumTenByBob, 10),
		strconv.FormatInt(atriumTenByCarol, 10),
	}
	if !reflect.DeepEqual(gotOrder, wantOrder) {
		t.Fatalf("booking id order %v, want %v", gotOrder, wantOrder)
	}
}

func TestExportDateRangeIsInclusiveInLocalDays(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	room := createRoom(t, instance, atriumName, crowdedRoomCapacity, harness.AlwaysOpenHours())
	alice := signedInMember(t, instance, "alice@example.test")
	mondayLate := bookSlot(t, instance, alice, room, "2027-01-04T23:00:00+01:00")
	tuesdayMidnight := bookSlot(t, instance, alice, room, "2027-01-05T00:00:00+01:00")
	tuesdayLate := bookSlot(t, instance, alice, room, "2027-01-05T23:00:00+01:00")
	wednesdayMidnight := bookSlot(t, instance, alice, room, "2027-01-06T00:00:00+01:00")

	rangeRows := []struct {
		name    string
		from    string
		to      string
		wantIDs []int64
	}{
		{name: "one day holds the two bookings inside it", from: tuesdayDate, to: tuesdayDate, wantIDs: []int64{tuesdayMidnight, tuesdayLate}},
		{name: "three days hold all four bookings", from: mondayDate, to: "2027-01-06", wantIDs: []int64{mondayLate, tuesdayMidnight, tuesdayLate, wednesdayMidnight}},
		{name: "a range without bookings holds the header only", from: "2027-01-10", to: "2027-01-10", wantIDs: nil},
	}
	for _, row := range rangeRows {
		t.Run(row.name, func(t *testing.T) {
			response := instance.ExportBookings(t, instance.AdminToken(t), rangeQuery(row.from, row.to))
			response.RequireStatus(t, http.StatusOK)
			records := harness.ReadCSV(t, response.Body)
			gotIDs := make([]int64, 0, len(records)-1)
			for _, record := range records[1:] {
				id, err := strconv.ParseInt(record[bookingIDColumn], 10, 64)
				if err != nil {
					t.Fatalf("booking_id %q: %v", record[bookingIDColumn], err)
				}
				gotIDs = append(gotIDs, id)
			}
			if len(gotIDs) != len(row.wantIDs) || (len(gotIDs) > 0 && !reflect.DeepEqual(gotIDs, row.wantIDs)) {
				t.Fatalf("booking ids %v, want %v", gotIDs, row.wantIDs)
			}
		})
	}
}

func TestRoomFilterExportsOnlyTheNamedRoom(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	atrium := createRoom(t, instance, atriumName, pairedRoomCapacity, officeHours())
	board := createRoom(t, instance, boardName, pairedRoomCapacity, officeHours())
	alice := signedInMember(t, instance, "alice@example.test")
	bob := signedInMember(t, instance, "bob@example.test")
	aliceBooking := bookSlot(t, instance, alice, atrium, tuesdayTenSlot)
	bobBooking := bookSlot(t, instance, bob, board, tuesdayTenSlot)
	advanceClockTo(t, instance, tuesdayTenThirty)
	instance.DeleteRoom(t, instance.AdminToken(t), atrium).RequireStatus(t, http.StatusNoContent)

	filterRows := []struct {
		name     string
		roomID   int64
		wantRoom string
		wantID   []int64
	}{
		{name: "the deleted room exports only its booking", roomID: atrium, wantRoom: atriumName, wantID: []int64{aliceBooking}},
		{name: "the other room exports only its booking", roomID: board, wantRoom: boardName, wantID: []int64{bobBooking}},
	}
	for _, row := range filterRows {
		t.Run(row.name, func(t *testing.T) {
			query := rangeQuery(tuesdayDate, tuesdayDate)
			query.Set("room_id", strconv.FormatInt(row.roomID, 10))
			response := instance.ExportBookings(t, instance.AdminToken(t), query)
			response.RequireStatus(t, http.StatusOK)
			records := harness.ReadCSV(t, response.Body)
			if len(records)-1 != len(row.wantID) {
				t.Fatalf("records %v, want %d booking", records, len(row.wantID))
			}
			if got := records[1][roomColumn]; got != row.wantRoom {
				t.Fatalf("room cell %q, want %q", got, row.wantRoom)
			}
			if got := records[1][bookingIDColumn]; got != strconv.FormatInt(row.wantID[0], 10) {
				t.Fatalf("booking id %s, want %d", got, row.wantID[0])
			}
		})
	}

	response := instance.ExportBookings(t, instance.AdminToken(t), rangeQuery(tuesdayDate, tuesdayDate))
	response.RequireStatus(t, http.StatusOK)
	if got := len(harness.ReadCSV(t, response.Body)) - 1; got != 2 {
		t.Fatalf("no filter exports %d bookings, want 2", got)
	}
}

func TestFormulaGuardPrefixesRiskyRoomNames(t *testing.T) {
	guardRows := []struct {
		roomName string
		wantCell string
	}{
		{roomName: "=SUM(A1)", wantCell: "'=SUM(A1)"},
		{roomName: "+1", wantCell: "'+1"},
		{roomName: "-1", wantCell: "'-1"},
		{roomName: "@x", wantCell: "'@x"},
		{roomName: "Plain", wantCell: "Plain"},
	}
	for index, row := range guardRows {
		t.Run(row.roomName, func(t *testing.T) {
			instance := harness.Start(t, harness.Options{})
			room := createRoom(t, instance, row.roomName, pairedRoomCapacity, officeHours())
			booker := signedInMember(t, instance, fmt.Sprintf("guard%d@example.test", index))
			booking := bookSlot(t, instance, booker, room, tuesdayTenSlot)

			records := exportDay(t, instance, tuesdayDate)
			if got := recordOf(t, records, booking)[roomColumn]; got != row.wantCell {
				t.Fatalf("room cell %q, want %q", got, row.wantCell)
			}
		})
	}
}

func TestFormulaGuardPrefixesEmailCells(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	room := createRoom(t, instance, atriumName, pairedRoomCapacity, officeHours())
	const formulaEmail = "=a@example.test"
	signUp := instance.Do(t, harness.Request{Method: http.MethodPost, Path: "/accounts", Body: harness.JSONBody(t, map[string]string{"email": formulaEmail, "password": memberPassword})})
	if signUp.Status != http.StatusCreated {
		t.Skipf("sign up of %s refused with status %d: %s", formulaEmail, signUp.Status, signUp.Body)
	}
	booker := instance.SignIn(t, formulaEmail, memberPassword)
	booking := bookSlot(t, instance, booker, room, tuesdayTenSlot)

	records := exportDay(t, instance, tuesdayDate)
	if got := recordOf(t, records, booking)[emailColumn]; got != "'"+formulaEmail {
		t.Fatalf("email cell %q, want %q", got, "'"+formulaEmail)
	}
}

func TestQuotedRoomNameReadsBackWholeInOneRecord(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	const quotedName = "a, \"b\"\nc"
	room := createRoom(t, instance, quotedName, pairedRoomCapacity, officeHours())
	alice := signedInMember(t, instance, "alice@example.test")
	booking := bookSlot(t, instance, alice, room, tuesdayTenSlot)

	records := exportDay(t, instance, tuesdayDate)
	record := recordOf(t, records, booking)
	if len(record) != headerRecordLength {
		t.Fatalf("record has %d fields, want %d: %v", len(record), headerRecordLength, record)
	}
	if got := record[roomColumn]; got != quotedName {
		t.Fatalf("room cell %q, want %q", got, quotedName)
	}
}

func TestFallBackDayExportsBothTwoOClockBookings(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	room := createRoom(t, instance, atriumName, crowdedRoomCapacity, harness.AlwaysOpenHours())
	advanceClockTo(t, instance, dayBeforeFallBackDate+"T08:00:00+02:00")
	summerTwo := signedInMember(t, instance, "summer@example.test")
	winterTwo := signedInMember(t, instance, "winter@example.test")
	summerBooking := bookSlot(t, instance, summerTwo, room, "2027-10-31T02:00:00+02:00")
	winterBooking := bookSlot(t, instance, winterTwo, room, "2027-10-31T02:00:00+01:00")

	records := exportDay(t, instance, fallBackDate)
	if len(records) != 3 {
		t.Fatalf("records %v, want both bookings", records)
	}
	if got := records[1][bookingIDColumn]; got != strconv.FormatInt(summerBooking, 10) {
		t.Fatalf("first record booking %s, want the +02:00 booking %d", got, summerBooking)
	}
	if got := records[2][bookingIDColumn]; got != strconv.FormatInt(winterBooking, 10) {
		t.Fatalf("second record booking %s, want the +01:00 booking %d", got, winterBooking)
	}
	if got := records[1][slotEndColumn]; got != "2027-10-31T02:00:00+01:00" {
		t.Fatalf("first slot_end %q, want 2027-10-31T02:00:00+01:00", got)
	}
	if got := records[2][slotEndColumn]; got != "2027-10-31T03:00:00+01:00" {
		t.Fatalf("second slot_end %q, want 2027-10-31T03:00:00+01:00", got)
	}
}

func TestRangeOfMaximumLengthIsAccepted(t *testing.T) {
	rangeRows := []struct {
		name string
		from string
		to   string
	}{
		{name: "2028 leap year is 366 days", from: "2028-01-01", to: "2028-12-31"},
		{name: "a range from 2027 to 2028 inclusive is 366 days", from: "2027-01-01", to: "2028-01-01"},
	}
	for _, row := range rangeRows {
		t.Run(row.name, func(t *testing.T) {
			instance := harness.Start(t, harness.Options{})
			response := instance.ExportBookings(t, instance.AdminToken(t), rangeQuery(row.from, row.to))
			response.RequireStatus(t, http.StatusOK)
		})
	}
}
