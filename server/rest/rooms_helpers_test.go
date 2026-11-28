package rest

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"roombooking/infrastructure/sqlite"
	accountsrepo "roombooking/repositories/accounts"
	bookingrepo "roombooking/repositories/booking"
	"roombooking/services/accounts"
	"roombooking/services/booking"
)

const (
	roomAdminEmail    = "admin@example.com"
	roomAdminPassword = "admin correct horse battery"
	roomsPath         = "/v1/rooms"
	roomHoursNone     = `{}`
	roomHoursWeek     = `{"monday":{"open":8,"close":18},"saturday":{"open":0,"close":24}}`
)

var roomZone = time.FixedZone("Configured", 2*60*60)

type roomsRig struct {
	handler  http.Handler
	accounts *accounts.Service
	db       *sql.DB
}

type rigOptions struct {
	location  *time.Location
	now       func() time.Time
	logs      io.Writer
	wrapStore func(booking.Store) booking.Store
}

func newRoomsRig(t *testing.T) roomsRig {
	t.Helper()
	return newRoomsRigInZone(t, roomZone)
}

func newRoomsRigInZone(t *testing.T, location *time.Location) roomsRig {
	t.Helper()
	return newRoomsRigAt(t, location, func() time.Time { return testStart })
}

func newRoomsRigAt(t *testing.T, location *time.Location, now func() time.Time) roomsRig {
	t.Helper()
	return newRoomsRigWith(t, rigOptions{location: location, now: now, logs: io.Discard})
}

func newRoomsRigWith(t *testing.T, options rigOptions) roomsRig {
	t.Helper()
	db, err := sqlite.Open(context.Background(), filepath.Join(t.TempDir(), "rooms.db"))
	if err != nil {
		t.Fatalf("sqlite.Open: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})
	accountService, err := accounts.NewService(accounts.Deps{
		Store:          accountsrepo.New(db),
		Now:            func() time.Time { return testStart },
		Random:         rand.Reader,
		HashIterations: testHashIterations,
		HashSlots:      testHashSlots,
	})
	if err != nil {
		t.Fatalf("accounts.NewService: %v", err)
	}
	issued := 0
	var store booking.Store = bookingrepo.New(db)
	if options.wrapStore != nil {
		store = options.wrapStore(store)
	}
	bookingService := booking.NewService(booking.Deps{
		Store:  store,
		Emails: accountService,
		Now:    options.now,
		NewID: func() string {
			issued++
			return fmt.Sprintf("room-%d", issued)
		},
		Location: options.location,
	})
	handler := NewHandler(Dependencies{
		Logger:    newJSONLogger(options.logs),
		Readiness: NewReadiness(passingCheck),
		Location:  options.location,
		Accounts:  accountService,
		Booking:   bookingService,
	})
	return roomsRig{handler: handler, accounts: accountService, db: db}
}

func (r roomsRig) adminToken(t *testing.T) accounts.Token {
	t.Helper()
	if err := r.accounts.EnsureAdmin(context.Background(), roomAdminEmail, roomAdminPassword); err != nil {
		t.Fatalf("EnsureAdmin: %v", err)
	}
	return mustSignIn(t, r.handler, roomAdminEmail, roomAdminPassword)
}

func (r roomsRig) memberToken(t *testing.T) accounts.Token {
	t.Helper()
	mustSignUp(t, r.handler, testEmail, testPassword)
	return mustSignIn(t, r.handler, testEmail, testPassword)
}

func roomBody(name string, capacity int, hours string) string {
	return fmt.Sprintf(`{"name":%q,"capacity":%d,"opening_hours":%s}`, name, capacity, hours)
}

func authorizedRequest(handler http.Handler, method, path string, token accounts.Token, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", bearer(token))
	}
	return serve(handler, request)
}

func mustCreateRoom(t *testing.T, handler http.Handler, token accounts.Token, name string) {
	t.Helper()
	recorder := authorizedRequest(handler, http.MethodPost, roomsPath, token, roomBody(name, 8, roomHoursWeek))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create room %q status = %d, body %s", name, recorder.Code, recorder.Body.String())
	}
}

func listedRooms(t *testing.T, handler http.Handler, token accounts.Token) []map[string]any {
	t.Helper()
	recorder := authorizedRequest(handler, http.MethodGet, roomsPath, token, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("list rooms status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	var body struct {
		Rooms []map[string]any `json:"rooms"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode rooms body: %v", err)
	}
	return body.Rooms
}
