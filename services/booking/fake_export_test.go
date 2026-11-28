package booking

import (
	"context"
	"slices"
	"strings"
)

func (f *fakeStore) RoomInHistory(_ context.Context, id RoomID) (Room, error) {
	for _, room := range slices.Concat(f.rooms, f.deletedRooms) {
		if room.ID == id {
			return room, nil
		}
	}
	return Room{}, ErrRoomNotFound
}

func (f *fakeStore) ExportPage(_ context.Context, page ExportPage) ([]BookingListing, error) {
	f.exportPages = append(f.exportPages, page)
	if f.exportPageErr != nil && len(f.exportPages) == f.exportErrCall {
		return nil, f.exportPageErr
	}
	return f.exportListings(page), nil
}

func (f *fakeStore) exportListings(page ExportPage) []BookingListing {
	var found []BookingListing
	for _, booking := range f.bookings {
		if !inWindow(booking.Start, page.From, page.To) || (page.Room != nil && booking.RoomID != *page.Room) {
			continue
		}
		listing := BookingListing{Booking: booking, RoomName: f.roomName(booking.RoomID)}
		if page.After == nil || compareExportListings(listing, cursorListing(*page.After)) > 0 {
			found = append(found, listing)
		}
	}
	slices.SortStableFunc(found, compareExportListings)
	return found[:min(len(found), page.Limit)]
}

func compareExportListings(a, b BookingListing) int {
	if order := a.Booking.Start.Compare(b.Booking.Start); order != 0 {
		return order
	}
	if order := strings.Compare(a.RoomName, b.RoomName); order != 0 {
		return order
	}
	if order := a.Booking.CreatedAt.Compare(b.Booking.CreatedAt); order != 0 {
		return order
	}
	return strings.Compare(string(a.Booking.ID), string(b.Booking.ID))
}

func cursorListing(cursor ExportCursor) BookingListing {
	return BookingListing{
		Booking:  Booking{ID: cursor.ID, Start: cursor.Start, CreatedAt: cursor.CreatedAt},
		RoomName: cursor.RoomName,
	}
}
