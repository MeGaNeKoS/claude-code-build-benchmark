package accounts

import (
	"testing"
)

func TestNewServiceAcceptsCompleteDeps(t *testing.T) {
	service, err := NewService(Deps{
		Store:          newFakeStore(),
		Now:            (&testClock{current: testStart}).now,
		Random:         newTestRandom(),
		HashIterations: testHashIterations,
		HashSlots:      testHashSlots,
	})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	if service == nil {
		t.Fatal("NewService returned nil service with no error")
	}
}
