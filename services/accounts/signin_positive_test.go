package accounts

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"testing"
	"time"
)

func TestSignInReturnsTokenAndStoresOnlyItsHash(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore()
	clock := &testClock{current: testStart}
	service := newTestService(t, store, clock)
	mustSignUp(t, service, "ann@example.com", "correct horse battery")

	token, err := service.SignIn(ctx, "ann@example.com", "correct horse battery")
	if err != nil {
		t.Fatalf("SignIn: %v", err)
	}

	raw, err := base64.RawURLEncoding.DecodeString(string(token))
	if err != nil || len(raw) != tokenBytes {
		t.Fatalf("token decodes to %d bytes, err %v; want %d bytes", len(raw), err, tokenBytes)
	}
	sum := sha256.Sum256([]byte(token))
	if len(store.sessions) != 1 {
		t.Fatalf("sessions = %d, want 1", len(store.sessions))
	}
	for hash, session := range store.sessions {
		if hash != TokenHash(sum) {
			t.Fatalf("stored hash = %x, want SHA-256 of the token %x", hash, sum)
		}
		if bytes.Equal(hash[:], []byte(token)) {
			t.Fatal("stored hash equals the token text")
		}
		if want := testStart.Add(24 * time.Hour); !session.ExpiresAt.Equal(want) {
			t.Fatalf("expiry = %v, want %v", session.ExpiresAt, want)
		}
	}
}
