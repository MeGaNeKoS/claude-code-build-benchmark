package waitlist_test

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	"roombooking/tests/harness"
)

func TestMyWaitlistListsOwnEntriesInSlotOrder(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 1, officeHours())
	shop := createRoom(t, instance, shopName, 1, officeHours())
	bob := signedInMember(t, instance, bobEmail)
	alice := signedInMember(t, instance, aliceEmail)
	carol := signedInMember(t, instance, carolEmail)
	dave := signedInMember(t, instance, daveEmail)
	bookSlot(t, instance, bob, hall.ID, tuesdayElevenStart)
	bookSlot(t, instance, bob, shop.ID, tuesdayNineStart)
	bookSlot(t, instance, bob, hall.ID, wednesdayTenStart)
	aliceTuesdayEleven := joinSlot(t, instance, alice, hall.ID, tuesdayElevenStart)
	aliceWednesdayTen := joinSlot(t, instance, alice, hall.ID, wednesdayTenStart)
	aliceTuesdayNine := joinSlot(t, instance, alice, shop.ID, tuesdayNineStart)
	carolTuesdayEleven := joinSlot(t, instance, carol, hall.ID, tuesdayElevenStart)
	if got, want := myEntries(t, instance, alice), []entryView{aliceTuesdayNine, aliceTuesdayEleven, aliceWednesdayTen}; !reflect.DeepEqual(got, want) {
		t.Errorf("alice lists %+v, want %+v", got, want)
	}
	if got, want := myEntries(t, instance, carol), []entryView{carolTuesdayEleven}; !reflect.DeepEqual(got, want) {
		t.Errorf("carol lists %+v, want %+v", got, want)
	}
	response := instance.MyWaitlist(t, dave).RequireStatus(t, http.StatusOK)
	if !strings.Contains(string(response.Body), `"entries":[]`) {
		t.Errorf("body %s, want an empty entries array", response.Body)
	}
}

func TestStartedSlotsLeaveMyWaitlistWithoutHousekeeping(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 1, officeHours())
	bob := signedInMember(t, instance, bobEmail)
	alice := signedInMember(t, instance, aliceEmail)
	bookSlot(t, instance, bob, hall.ID, tuesdayNineStart)
	bookSlot(t, instance, bob, hall.ID, tuesdayTenStart)
	joinSlot(t, instance, alice, hall.ID, tuesdayNineStart)
	joinSlot(t, instance, alice, hall.ID, tuesdayTenStart)
	rows := []struct {
		name  string
		clock string
		want  []string
	}{
		{name: "08:59:59, both slots ahead", clock: "2027-01-05T08:59:59+01:00", want: []string{tuesdayNineStart, tuesdayTenStart}},
		{name: "09:00, only 10:00 ahead", clock: tuesdayNineStart, want: []string{tuesdayTenStart}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			advanceClockTo(t, instance, row.clock)
			token := signInAgain(t, instance, aliceEmail)
			if got := entrySlotStarts(myEntries(t, instance, token)); !reflect.DeepEqual(got, row.want) {
				t.Errorf("listed slots %v, want %v", got, row.want)
			}
		})
	}
	startedRows := instance.WaitlistRowsAt(t, hall.ID, mustParseInstant(t, tuesdayNineStart))
	if len(startedRows) != 1 || startedRows[0].Status != "waiting" || startedRows[0].EndedAt != nil {
		t.Errorf("09:00 rows %+v, want one waiting row with ended_at NULL", startedRows)
	}
}
