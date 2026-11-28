package rest

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"roombooking/services/accounts"
)

const (
	waitlistEntriesPath = "/v1/waitlist-entries"
	myWaitlistPath      = "/v1/me/waitlist-entries"
	thirdMemberEmail    = "cam@example.com"
	waitlistQuery       = "from=2026-11-29&to=2026-11-30"
	slotStartMonday1100 = "2026-11-30T11:00:00+02:00"
	joinedAtTestStart   = "2026-11-29T14:00:00+02:00"
)

func postWaitlist(rig roomsRig, token accounts.Token, body string) *httptest.ResponseRecorder {
	return authorizedRequest(rig.handler, http.MethodPost, waitlistEntriesPath, token, body)
}

func mustJoinWaitlist(t *testing.T, rig roomsRig, token accounts.Token, roomID, start string) map[string]any {
	t.Helper()
	recorder := postWaitlist(rig, token, bookingBody(roomID, start))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("join %s status = %d, body %s", start, recorder.Code, recorder.Body.String())
	}
	return decodeObject(t, recorder.Body)
}

func withdrawWaitlistRecorder(rig roomsRig, token accounts.Token, id string) *httptest.ResponseRecorder {
	return authorizedRequest(rig.handler, http.MethodPost, waitlistEntriesPath+"/"+id+"/withdraw", token, "")
}

func myWaitlistRecorder(rig roomsRig, token accounts.Token, query string) *httptest.ResponseRecorder {
	path := myWaitlistPath
	if query != "" {
		path += "?" + query
	}
	return authorizedRequest(rig.handler, http.MethodGet, path, token, "")
}

func listedWaitlistEntries(t *testing.T, rig roomsRig, token accounts.Token, query string) []map[string]any {
	t.Helper()
	recorder := myWaitlistRecorder(rig, token, query)
	if recorder.Code != http.StatusOK {
		t.Fatalf("list waitlist status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	var listed []map[string]any
	for _, entry := range decodeObject(t, recorder.Body)["entries"].([]any) {
		listed = append(listed, entry.(map[string]any))
	}
	return listed
}

func listedEntryByID(t *testing.T, listed []map[string]any, id any) map[string]any {
	t.Helper()
	for _, entry := range listed {
		if entry["id"] == id {
			return entry
		}
	}
	t.Fatalf("entry %v not in listing %v", id, listed)
	return nil
}

func deleteRoomRecorder(rig roomsRig, token accounts.Token, roomID string) *httptest.ResponseRecorder {
	return authorizedRequest(rig.handler, http.MethodDelete, fmt.Sprintf("%s/%s", roomsPath, roomID), token, "")
}
