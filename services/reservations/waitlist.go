package reservations

import (
	"context"
	"time"

	"room-booking/services/accounts"
)

type WaitlistID int64

type WaitEntry struct {
	ID        WaitlistID
	AccountID accounts.ID
	SlotRequest
}

func ParseWaitlistID(raw string) (WaitlistID, error) {
	id, err := parsePositiveID(raw)
	if err != nil {
		return 0, invalidField("entry_id", "positive_integer", "Enter a positive waitlist entry ID.")
	}
	return WaitlistID(id), nil
}

func (s *Service) JoinWaitlist(ctx context.Context, actor accounts.Actor, target SlotRequest) (WaitEntry, error) {
	entry := WaitEntry{AccountID: actor.ID, SlotRequest: target}
	err := s.store.Write(ctx, func(writer Writer) error {
		now := s.now()
		if err := writer.DiscardExpiredWaitlist(now); err != nil {
			return err
		}
		room, err := s.bookableRoom(writer, target, now)
		if err != nil {
			return err
		}
		if err := canJoinWaitlist(writer, entry, room.Capacity); err != nil {
			return err
		}
		entry.ID, err = writer.AddWaitEntry(entry)
		return err
	})
	entry.Start = entry.Start.In(s.zone)
	return entry, err
}

func canJoinWaitlist(writer Writer, entry WaitEntry, capacity int64) error {
	holds, err := writer.HoldsBooking(entry.AccountID, entry.Start, 0)
	if err != nil {
		return err
	}
	if holds {
		return ErrBookingOverlap
	}
	seats, err := writer.Occupancy(entry.SlotRequest)
	if err != nil {
		return err
	}
	if seats < capacity {
		return ErrSlotHasSpace
	}
	return nil
}

func (s *Service) OwnWaitlist(ctx context.Context, actor accounts.Actor) ([]WaitEntry, error) {
	entries, err := s.store.OwnWaitlist(ctx, actor.ID, s.now())
	if err != nil {
		return nil, err
	}
	for i := range entries {
		entries[i].Start = entries[i].Start.In(s.zone)
	}
	return entries, nil
}

func (s *Service) WithdrawWaitlist(ctx context.Context, actor accounts.Actor, id WaitlistID) error {
	return s.store.Write(ctx, func(writer Writer) error {
		now := s.now()
		if err := writer.DiscardExpiredWaitlist(now); err != nil {
			return err
		}
		entry, err := writer.WaitEntry(id)
		if err != nil {
			return err
		}
		if entry.AccountID != actor.ID {
			return ErrWaitlistOwnerRequired
		}
		return writer.RemoveWaitEntry(id)
	})
}

type release struct {
	slot SlotRequest
	now  time.Time
}

func (s *Service) releaseSlot(writer Writer, released release) error {
	if err := writer.DiscardExpiredWaitlist(released.now); err != nil {
		return err
	}
	room, err := writer.ActiveRoom(released.slot.RoomID)
	if err != nil {
		return err
	}
	return promoteSlot(writer, released, room.Capacity)
}

func promoteSlot(writer Writer, released release, capacity int64) error {
	entries, err := writer.SlotWaitlist(released.slot)
	if err != nil || len(entries) == 0 {
		return err
	}
	seats, err := writer.Occupancy(released.slot)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		holds, err := writer.HoldsBooking(entry.AccountID, entry.Start, 0)
		if err != nil {
			return err
		}
		if !holds && seats >= capacity {
			continue
		}
		if !holds {
			booking := newBooking(entry.AccountID, entry.SlotRequest, released.now)
			if _, err := writer.CreateBooking(booking); err != nil {
				return err
			}
			seats++
		}
		if err := writer.RemoveWaitEntry(entry.ID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) reconcileRoomWaitlist(writer Writer, room Room, raisedCapacity bool, now time.Time) error {
	if err := writer.DiscardExpiredWaitlist(now); err != nil {
		return err
	}
	starts, err := writer.WaitingStarts(room.ID)
	if err != nil {
		return err
	}
	for _, start := range starts {
		slot := SlotRequest{RoomID: room.ID, Start: start}
		if !slotIsOpen(room.Ranges, start.In(s.zone)) {
			if err := writer.RemoveSlotWaitlist(slot); err != nil {
				return err
			}
			continue
		}
		if raisedCapacity {
			if err := promoteSlot(writer, release{slot: slot, now: now}, room.Capacity); err != nil {
				return err
			}
		}
	}
	return nil
}
