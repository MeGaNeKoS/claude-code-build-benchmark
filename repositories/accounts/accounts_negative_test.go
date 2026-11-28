package accounts

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"roombooking/services/accounts"
)

const testConcurrentCreateLimit = 10 * time.Second

func TestAccountLookupsReturnNotFoundForUnknownValues(t *testing.T) {
	ts := openTestStore(t)
	rows := []struct {
		name   string
		lookup func() error
	}{
		{name: "AccountByEmail", lookup: func() error {
			_, err := ts.store.AccountByEmail(context.Background(), "nobody@example.com")
			return err
		}},
		{name: "AccountByID", lookup: func() error {
			_, err := ts.store.AccountByID(context.Background(), "nobody")
			return err
		}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			if err := row.lookup(); !errors.Is(err, accounts.ErrAccountNotFound) {
				t.Fatalf("error = %v, want ErrAccountNotFound", err)
			}
		})
	}
}

func TestCreateAccountRefusesSequentialDuplicateEmail(t *testing.T) {
	ts := openTestStore(t)
	mustCreateAccount(t, ts.store, testAccount("acc1", "ann@example.com"))

	err := ts.store.CreateAccount(context.Background(), testAccount("acc2", "ann@example.com"))

	if !errors.Is(err, accounts.ErrEmailTaken) {
		t.Fatalf("duplicate CreateAccount error = %v, want ErrEmailTaken", err)
	}
}

func TestCreateAccountLetsExactlyOneConcurrentDuplicateEmailIn(t *testing.T) {
	ts := openTestStore(t)
	const racers = 2
	start := make(chan struct{})
	results := make(chan error, racers)
	var group sync.WaitGroup
	for index := range racers {
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			results <- ts.store.CreateAccount(context.Background(),
				testAccount(accounts.AccountID([]string{"racer0", "racer1"}[index]), "ann@example.com"))
		}()
	}
	close(start)

	var succeeded, taken int
	deadline := time.After(testConcurrentCreateLimit)
	for range racers {
		select {
		case err := <-results:
			switch {
			case err == nil:
				succeeded++
			case errors.Is(err, accounts.ErrEmailTaken):
				taken++
			default:
				t.Fatalf("concurrent CreateAccount error = %v, want nil or ErrEmailTaken", err)
			}
		case <-deadline:
			t.Fatalf("concurrent creates did not finish within %v", testConcurrentCreateLimit)
		}
	}
	group.Wait()
	if succeeded != 1 || taken != 1 {
		t.Fatalf("succeeded = %d, taken = %d; want 1 and 1", succeeded, taken)
	}
}

func TestCreateAccountReturnsStorageBusyWhileAnotherWriterHoldsTheLock(t *testing.T) {
	ts := openTestStore(t)
	holdWriteLock(t, ts.path)
	ctx, cancel := context.WithTimeout(context.Background(), testHeldWriteLimit)
	defer cancel()

	err := ts.store.CreateAccount(ctx, testAccount("acc1", "ann@example.com"))

	if !errors.Is(err, accounts.ErrStorageBusy) {
		t.Fatalf("CreateAccount error = %v, want ErrStorageBusy", err)
	}
}

func TestSchemaRefusesSessionForMissingAccountAndUnknownRole(t *testing.T) {
	ts := openTestStore(t)
	mustCreateAccount(t, ts.store, testAccount("acc1", "ann@example.com"))
	rows := []struct {
		name  string
		query string
	}{
		{name: "session for a missing account", query: `INSERT INTO sessions (token_hash, account_id, expires_at) VALUES (x'00', 'missing', 0)`},
		{name: "account with role owner", query: `INSERT INTO accounts (id, email, role, password_hash, created_at) VALUES ('o1', 'owner@example.com', 'owner', 'h', 0)`},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			if _, err := ts.db.ExecContext(context.Background(), row.query); err == nil {
				t.Fatal("insert succeeded, want the schema to refuse it")
			}
		})
	}
}
