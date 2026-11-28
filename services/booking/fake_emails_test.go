package booking

import (
	"context"

	"roombooking/services/accounts"
)

type fakeEmails struct {
	emails map[accounts.AccountID]accounts.Email
	err    error
	calls  [][]accounts.AccountID
}

func (f *fakeEmails) EmailsByID(_ context.Context, ids []accounts.AccountID) (map[accounts.AccountID]accounts.Email, error) {
	f.calls = append(f.calls, ids)
	if f.err != nil {
		return nil, f.err
	}
	return f.emails, nil
}
