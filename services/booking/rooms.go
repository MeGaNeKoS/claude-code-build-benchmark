package booking

import (
	"context"

	"roombooking/services/accounts"
)

func (s *Service) CreateRoom(ctx context.Context, caller accounts.Caller, input RoomInput) (Room, error) {
	if err := requireAdmin(caller); err != nil {
		return Room{}, err
	}
	checked, err := checkRoomInput(input)
	if err != nil {
		return Room{}, err
	}
	return s.store.CreateRoom(ctx, NewRoom{Input: checked, NameKey: roomNameKey(checked.Name), CreatedAt: s.clock()})
}

func (s *Service) ListRooms(ctx context.Context) ([]Room, error) {
	return s.store.ListLiveRooms(ctx)
}

func (s *Service) GetRoom(ctx context.Context, id RoomID) (Room, error) {
	return s.store.FindLiveRoom(ctx, id)
}

func requireAdmin(caller accounts.Caller) error {
	if caller.Role != accounts.RoleAdmin {
		return ErrAdminOnly
	}
	return nil
}
