package accounts

import (
	"context"
	"io"
	"math/rand/v2"
	"testing"
	"time"
)

const (
	testHashIterations = 1000
	testHashSlots      = 2
)

var testStart = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

type testClock struct {
	current time.Time
}

func (c *testClock) now() time.Time {
	return c.current
}

func newTestRandom() io.Reader {
	var seed [32]byte
	seed[0] = 1
	return rand.NewChaCha8(seed)
}

func newTestService(t *testing.T, store Store, clock *testClock) *Service {
	t.Helper()
	return newServiceWithIterations(t, store, clock, testHashIterations)
}

func newServiceWithIterations(t *testing.T, store Store, clock *testClock, iterations int) *Service {
	t.Helper()
	service, err := NewService(Deps{
		Store:          store,
		Now:            clock.now,
		Random:         newTestRandom(),
		HashIterations: iterations,
		HashSlots:      testHashSlots,
	})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	return service
}

func mustSignUp(t *testing.T, service *Service, email, password string) Account {
	t.Helper()
	account, err := service.SignUp(context.Background(), email, password)
	if err != nil {
		t.Fatalf("SignUp(%q): %v", email, err)
	}
	return account
}

func mustSignIn(t *testing.T, service *Service, email, password string) Token {
	t.Helper()
	token, err := service.SignIn(context.Background(), email, password)
	if err != nil {
		t.Fatalf("SignIn(%q): %v", email, err)
	}
	return token
}
