package accounts

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"roombooking/tests/testapp"
)

const (
	wrongPassword             = "wrong password text"
	throttledCode             = "too_many_attempts"
	retryAfterHeader          = "Retry-After"
	retryAfterFromFourMinutes = "660"
	throttleFailureLimit      = 5
)

func failSignIns(t testing.TB, program *testapp.Program, email string, count int, spacing time.Duration) {
	t.Helper()
	for attempt := range count {
		got := signIn(t, program.Server.URL, email, wrongPassword)
		assertUnauthorized(t, got, signInRefusedCode)
		if attempt < count-1 {
			program.Clock.Set(program.Clock.Now().Add(spacing))
		}
	}
}

func timedSignIn(t testing.TB, serverURL, email, password string) (reply, time.Duration) {
	t.Helper()
	started := time.Now()
	got := signIn(t, serverURL, email, password)
	return got, time.Since(started)
}

func fastestOf(samples []time.Duration) time.Duration {
	fastest := samples[0]
	for _, sample := range samples[1:] {
		fastest = min(fastest, sample)
	}
	return fastest
}

func storedSignInFailures(t testing.TB, databasePath, email string) []time.Time {
	t.Helper()
	database, err := sql.Open("sqlite", databasePath)
	if err != nil {
		t.Fatalf("open database %s: %v", databasePath, err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	}()
	rows, err := database.QueryContext(context.Background(), "SELECT failed_at FROM sign_in_failures WHERE email = ? ORDER BY failed_at", email)
	if err != nil {
		t.Fatalf("read sign in failures: %v", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			t.Errorf("close failure rows: %v", err)
		}
	}()
	var failures []time.Time
	for rows.Next() {
		var failedAt int64
		if err := rows.Scan(&failedAt); err != nil {
			t.Fatalf("scan failure row: %v", err)
		}
		failures = append(failures, time.Unix(failedAt, 0))
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate failure rows: %v", err)
	}
	return failures
}
