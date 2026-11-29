package scheduling

import (
	"context"

	accountsservice "roombooking/services/accounts"
)

func (s *Service) JoinWaitlist(ctx context.Context, caller accountsservice.AccountID, request BookRequest) (WaitlistEntry, error) {
	slot, err := s.grid.ParseSlotStart(request.SlotStart)
	if err != nil {
		return WaitlistEntry{}, err
	}
	now := s.clock.Now()
	var entry WaitlistEntry
	err = s.store.InTransaction(ctx, func(tx Tx) error {
		room, err := s.findBookableRoom(ctx, tx, request.RoomID, slot, now)
		if err != nil {
			return err
		}
		occupancy, err := tx.SlotOccupancy(ctx, room.ID, slot, caller)
		if err != nil {
			return err
		}
		if err := checkWaitlistJoinable(occupancy, room.Capacity); err != nil {
			return err
		}
		inserted, err := tx.InsertWaitlistEntry(ctx, NewWaitlistEntry{
			RoomID:    room.ID,
			AccountID: caller,
			SlotStart: slot,
			JoinedAt:  now,
		})
		if err != nil {
			return err
		}
		entry = inserted
		return nil
	})
	if err != nil {
		return WaitlistEntry{}, err
	}
	return entry, nil
}

func (s *Service) MyWaitlistEntries(ctx context.Context, caller accountsservice.AccountID) ([]WaitlistEntryWithRoom, error) {
	now := s.clock.Now()
	var entries []WaitlistEntryWithRoom
	err := s.store.InTransaction(ctx, func(tx Tx) error {
		listed, err := tx.WaitingEntriesOfAccount(ctx, caller, now)
		if err != nil {
			return err
		}
		entries = listed
		return nil
	})
	if err != nil {
		return nil, err
	}
	return entries, nil
}
