package booking

import (
	"context"
	"errors"

	"roombooking/services/booking"
)

var ErrRoomChangesNotBuilt = errors.New("bookingrepo: room changes are not built")

func (s *Store) ReplaceRoom(_ context.Context, _ booking.RoomReplace) (booking.Room, error) {
	return booking.Room{}, ErrRoomChangesNotBuilt
}

func (s *Store) DeleteRoom(_ context.Context, _ booking.RoomDelete) error {
	return ErrRoomChangesNotBuilt
}
