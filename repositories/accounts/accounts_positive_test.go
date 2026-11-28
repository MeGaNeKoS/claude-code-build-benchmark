package accounts

import (
	"context"
	"reflect"
	"testing"

	"roombooking/services/accounts"
)

func TestCreateAccountRoundTripsEveryField(t *testing.T) {
	ts := openTestStore(t)
	want := testAccount("acc1", "ann@example.com")
	mustCreateAccount(t, ts.store, want)

	byEmail, err := ts.store.AccountByEmail(context.Background(), "ann@example.com")
	if err != nil {
		t.Fatalf("AccountByEmail: %v", err)
	}
	byID, err := ts.store.AccountByID(context.Background(), "acc1")
	if err != nil {
		t.Fatalf("AccountByID: %v", err)
	}
	for name, got := range map[string]accounts.Account{"AccountByEmail": byEmail, "AccountByID": byID} {
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s = %+v, want %+v", name, got, want)
		}
	}
}

func TestEmailsByIDReturnsOnlyRequestedExistingAccounts(t *testing.T) {
	ts := openTestStore(t)
	mustCreateAccount(t, ts.store, testAccount("a1", "ann@example.com"))
	mustCreateAccount(t, ts.store, testAccount("b2", "bob@example.com"))
	mustCreateAccount(t, ts.store, testAccount("c3", "cy@example.com"))
	mustCreateAccount(t, ts.store, testAccount("w'x)", "weird@example.com"))
	rows := []struct {
		name string
		ids  []accounts.AccountID
		want map[accounts.AccountID]accounts.Email
	}{
		{
			name: "two existing and one unknown",
			ids:  []accounts.AccountID{"a1", "c3", "unknown"},
			want: map[accounts.AccountID]accounts.Email{"a1": "ann@example.com", "c3": "cy@example.com"},
		},
		{
			name: "id holding a quote and a parenthesis",
			ids:  []accounts.AccountID{"w'x)"},
			want: map[accounts.AccountID]accounts.Email{"w'x)": "weird@example.com"},
		},
		{
			name: "empty list",
			ids:  nil,
			want: map[accounts.AccountID]accounts.Email{},
		},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			got, err := ts.store.EmailsByID(context.Background(), row.ids)
			if err != nil {
				t.Fatalf("EmailsByID: %v", err)
			}
			if !reflect.DeepEqual(got, row.want) {
				t.Errorf("EmailsByID = %v, want %v", got, row.want)
			}
		})
	}
}

func TestSchemaAcceptsMemberAccountWithItsSession(t *testing.T) {
	ts := openTestStore(t)
	mustCreateAccount(t, ts.store, testAccount("acc1", "ann@example.com"))
	if _, err := ts.db.ExecContext(context.Background(),
		`INSERT INTO sessions (token_hash, account_id, expires_at) VALUES (x'00', 'acc1', 0)`); err != nil {
		t.Fatalf("session for an existing account: %v", err)
	}
}
