package accounts

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSignInRefusesEveryBadCredentialWithOneHashEach(t *testing.T) {
	rows := []struct {
		name     string
		email    string
		password string
	}{
		{name: "wrong password", email: "ann@example.com", password: "wrong horse battery"},
		{name: "unknown email", email: "bob@example.com", password: "correct horse battery"},
		{name: "malformed email", email: "ann", password: "correct horse battery"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			service := newTestService(t, newFakeStore(), &testClock{current: testStart})
			mustSignUp(t, service, "ann@example.com", "correct horse battery")
			hashes := 0
			service.onHashStart = func() { hashes++ }

			_, err := service.SignIn(context.Background(), row.email, row.password)

			if !errors.Is(err, ErrInvalidCredentials) {
				t.Fatalf("SignIn error = %v, want ErrInvalidCredentials", err)
			}
			if hashes != 1 {
				t.Fatalf("password hashes = %d, want 1", hashes)
			}
		})
	}
}

func TestSignInRefusesWhenEveryHashSlotIsHeldUntilTheCallerLeaves(t *testing.T) {
	service := newTestService(t, newFakeStore(), &testClock{current: testStart})
	mustSignUp(t, service, "ann@example.com", "correct horse battery")
	for range testHashSlots {
		service.slots <- struct{}{}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	started := time.Now()

	_, err := service.SignIn(ctx, "ann@example.com", "correct horse battery")

	if !errors.Is(err, ErrBusy) {
		t.Fatalf("SignIn error = %v, want ErrBusy", err)
	}
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("SignIn waited %v for a slot, want under 1s", elapsed)
	}
}
