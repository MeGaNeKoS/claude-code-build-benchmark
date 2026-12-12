package booking

func (s *Service) reconcile(tx Writer, room Room) error {
	if err := tx.Expire(s.now()); err != nil {
		return err
	}
	starts, err := tx.QueuedStarts(room.ID)
	if err != nil {
		return err
	}
	for _, start := range starts {
		slot := Slot{room.ID, start.In(s.zone)}
		if room.open(slot.Start) {
			err = s.promote(tx, slot, room.Capacity)
		} else {
			err = tx.DropQueue(slot)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) promote(tx Writer, slot Slot, capacity int) error {
	taken, err := tx.Taken(slot)
	if err != nil {
		return err
	}
	for taken < capacity {
		if !slot.Start.After(s.now()) {
			return tx.DropQueue(slot)
		}
		owner, err := tx.Pop(slot)
		if err != nil || owner == 0 {
			return err
		}
		request := Request{Slot: slot, OwnerID: owner}
		holds, err := tx.Holds(request, 0)
		if err != nil {
			return err
		}
		if holds {
			continue
		}
		if _, err := s.confirm(tx, request); err != nil {
			return err
		}
		taken++
	}
	return nil
}
