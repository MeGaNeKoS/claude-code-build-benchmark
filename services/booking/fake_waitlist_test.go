package booking

import (
	"context"
	"slices"
	"time"

	"roombooking/services/accounts"
)

func (f *fakeStore) JoinWaitlist(ctx context.Context, join EntryJoin) error {
	room, err := f.RoomByID(ctx, join.Entry.RoomID)
	if err != nil {
		return err
	}
	view := JoinView{
		Slot: SlotView{
			Room:          room,
			Confirmed:     f.confirmedAt(room.ID, join.Entry.Start),
			HolderHasHour: f.holdsHour(join.Entry.Account, join.Entry.Start, ""),
		},
		AlreadyWaiting: f.waitingFor(join.Entry.Account, room.ID, join.Entry.Start),
	}
	if err := join.Decide(view); err != nil {
		return err
	}
	f.entries = append(f.entries, join.Entry)
	return nil
}

func (f *fakeStore) WithdrawEntry(_ context.Context, withdraw EntryWithdraw) (WaitingEntry, error) {
	index := slices.IndexFunc(f.entries, func(entry WaitingEntry) bool { return entry.ID == withdraw.ID })
	if index < 0 {
		return WaitingEntry{}, ErrEntryNotFound
	}
	next, err := withdraw.Decide(f.entries[index])
	if err != nil {
		return WaitingEntry{}, err
	}
	f.entries[index] = next
	return next, nil
}

func (f *fakeStore) EntriesOf(_ context.Context, account accounts.AccountID, from, to time.Time) ([]EntryListing, error) {
	f.entriesOfCalls++
	var found []EntryListing
	for _, entry := range f.entries {
		if entry.Account == account && inWindow(entry.Start, from, to) {
			found = append(found, EntryListing{Entry: entry, RoomName: f.roomName(entry.RoomID)})
		}
	}
	slices.SortStableFunc(found, byStartThenJoin)
	return found, nil
}

func byStartThenJoin(a, b EntryListing) int {
	if order := a.Entry.Start.Compare(b.Entry.Start); order != 0 {
		return order
	}
	return a.Entry.JoinedAt.Compare(b.Entry.JoinedAt)
}

func (f *fakeStore) waitingFor(account accounts.AccountID, room RoomID, start time.Time) bool {
	return slices.ContainsFunc(f.entries, func(entry WaitingEntry) bool {
		return entry.State == EntryWaiting && entry.Account == account && entry.RoomID == room && entry.Start.Equal(start)
	})
}

func (f *fakeStore) waitingOfHolderAt(account accounts.AccountID, start time.Time) []WaitingEntry {
	return f.waitingWhere(func(entry WaitingEntry) bool {
		return entry.Account == account && entry.Start.Equal(start)
	})
}

func (f *fakeStore) waitingIn(room RoomID) []WaitingEntry {
	return f.waitingWhere(func(entry WaitingEntry) bool { return entry.RoomID == room })
}

func (f *fakeStore) waitingWhere(match func(entry WaitingEntry) bool) []WaitingEntry {
	var found []WaitingEntry
	for _, entry := range f.entries {
		if entry.State == EntryWaiting && match(entry) {
			found = append(found, entry)
		}
	}
	return found
}

func (f *fakeStore) ExpireEntries(_ context.Context, expiry EntryExpiry) error {
	started := f.waitingWhere(func(entry WaitingEntry) bool {
		return !entry.Start.After(expiry.StartedBy)
	})
	next, err := expiry.Decide(started)
	if err != nil {
		return err
	}
	return f.endEntries(next)
}

func (f *fakeStore) endEntries(entries []WaitingEntry) error {
	indexes := make([]int, 0, len(entries))
	for _, entry := range entries {
		index := slices.IndexFunc(f.entries, func(stored WaitingEntry) bool { return stored.ID == entry.ID })
		if index < 0 {
			return ErrEntryNotFound
		}
		indexes = append(indexes, index)
	}
	for position, index := range indexes {
		f.entries[index] = entries[position]
	}
	return nil
}
