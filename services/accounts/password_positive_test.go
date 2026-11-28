package accounts

import (
	"context"
	"strings"
	"testing"
)

func TestCheckPasswordLengthAcceptsTwelveToOneHundredTwentyEightRunes(t *testing.T) {
	rows := []struct {
		name     string
		password string
	}{
		{name: "twelve ASCII characters", password: strings.Repeat("a", 12)},
		{name: "one hundred twenty eight ASCII characters", password: strings.Repeat("a", 128)},
		{name: "twelve multibyte characters", password: strings.Repeat("é", 12)},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			if err := checkPasswordLength(row.password); err != nil {
				t.Fatalf("checkPasswordLength refused %q: %v", row.password, err)
			}
		})
	}
}

func TestPasswordHashVerifiesRightAndRefusesWrong(t *testing.T) {
	ctx := context.Background()
	service := newTestService(t, newFakeStore(), &testClock{current: testStart})
	stored, err := service.hashPassword(ctx, "correct horse battery")
	if err != nil {
		t.Fatalf("hashPassword: %v", err)
	}

	right, err := service.verifyPassword(ctx, stored, "correct horse battery")
	if err != nil || !right {
		t.Fatalf("verify right password = %v, %v; want true, nil", right, err)
	}
	wrong, err := service.verifyPassword(ctx, stored, "wrong horse battery")
	if err != nil || wrong {
		t.Fatalf("verify wrong password = %v, %v; want false, nil", wrong, err)
	}
}

func TestPasswordHashVerifiesWithIterationsRecordedInTheHash(t *testing.T) {
	ctx := context.Background()
	clock := &testClock{current: testStart}
	stronger := newServiceWithIterations(t, newFakeStore(), clock, 2000)
	stored, err := stronger.hashPassword(ctx, "correct horse battery")
	if err != nil {
		t.Fatalf("hashPassword: %v", err)
	}

	weaker := newServiceWithIterations(t, newFakeStore(), clock, testHashIterations)
	matches, err := weaker.verifyPassword(ctx, stored, "correct horse battery")
	if err != nil || !matches {
		t.Fatalf("verify with stored 2000 iterations = %v, %v; want true, nil", matches, err)
	}
}
