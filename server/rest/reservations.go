package rest

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"time"

	"room-booking/services/reservations"
)

func reservationProblem(err error) error {
	var validation *reservations.ValidationError
	var conflict *reservations.RoomConflict
	switch {
	case errors.As(err, &validation):
		fields := make([]fieldError, 0, len(validation.Fields))
		for _, field := range validation.Fields {
			fields = append(fields, fieldError{Field: field.Field, Code: field.Code, Detail: field.Detail})
		}
		return &problem{category: requestInvalid, detail: "Correct the indicated fields.", fields: fields}
	case errors.Is(err, reservations.ErrPermissionRequired):
		return &problem{category: permissionRequired, detail: "This operation requires the admin role."}
	case errors.Is(err, reservations.ErrBookingOwnerRequired):
		return &problem{category: permissionRequired, detail: "This operation requires the booking owner."}
	case errors.Is(err, reservations.ErrWaitlistOwnerRequired):
		return &problem{category: permissionRequired, detail: "This operation requires the waitlist entry owner."}
	case errors.Is(err, reservations.ErrNotFound):
		return &problem{category: notFound, detail: "Select an existing room or resource."}
	case errors.Is(err, reservations.ErrRoomNameInUse):
		return &problem{category: roomNameInUse, detail: "Choose a name that is not used by an active room."}
	case errors.Is(err, reservations.ErrSlotUnavailable):
		return &problem{category: slotUnavailable, detail: "Choose an open, whole hour strictly in the future through local day 30."}
	case errors.Is(err, reservations.ErrSlotFull):
		return &problem{category: slotFull, detail: "Choose a slot with an available seat."}
	case errors.Is(err, reservations.ErrBookingOverlap):
		return &problem{category: bookingOverlap, detail: "Choose another start. You already hold a booking at this instant."}
	case errors.Is(err, reservations.ErrBookingStarted):
		return &problem{category: bookingStarted, detail: "Choose a booking that has not started."}
	case errors.Is(err, reservations.ErrBookingAlreadyCancelled):
		return &problem{category: bookingAlreadyCancelled, detail: "Choose a confirmed booking."}
	case errors.Is(err, reservations.ErrBookingUnchanged):
		return &problem{category: bookingUnchanged, detail: "Choose a different room or start."}
	case errors.Is(err, reservations.ErrWaitlistAlreadyJoined):
		return &problem{category: waitlistAlreadyJoined, detail: "View your existing waitlist entry."}
	case errors.Is(err, reservations.ErrSlotHasSpace):
		return &problem{category: slotHasSpace, detail: "Book the slot directly while it has space."}
	case errors.As(err, &conflict):
		return roomConflictProblem(conflict)
	case errors.Is(err, reservations.ErrStorageUnavailable):
		return &problem{category: storageUnavailable, detail: "Storage is temporarily busy. Try again."}
	default:
		return err
	}
}

type roomConflictBody struct {
	RoomID      reservations.RoomID `json:"room_id"`
	Start       string              `json:"start"`
	Occupancy   int64               `json:"occupancy"`
	Action      string              `json:"action"`
	Replacement *roomDetailsBody    `json:"replacement,omitempty"`
}

func roomConflictProblem(conflict *reservations.RoomConflict) *problem {
	body := &roomConflictBody{RoomID: conflict.RoomID, Start: formatInstant(conflict.Slot.Start), Occupancy: conflict.Slot.Count}
	if conflict.Replacement == nil {
		body.Action = "delete"
		return &problem{category: roomHasFutureBookings, detail: "Cancel or move affected future bookings before deleting their room.", conflict: body}
	}
	body.Action = "edit"
	replacement := describeRoomDetails(reservations.Room{ID: conflict.RoomID, RoomSpec: *conflict.Replacement})
	body.Replacement = &replacement
	return &problem{category: roomChangeStrandsBookings, detail: "Keep enough seats and opening hours for the affected slot or move its bookings first.", conflict: body}
}

func readQuery(r *http.Request, supported ...string) (url.Values, error) {
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return nil, &problem{category: requestInvalid, detail: "Send valid URL query parameters."}
	}
	for key, values := range query {
		if !slices.Contains(supported, key) || len(values) != 1 {
			return nil, &problem{category: requestInvalid, detail: "Send each supported query parameter at most once."}
		}
	}
	return query, nil
}

func queryRoomID(query url.Values) (*reservations.RoomID, error) {
	if !query.Has("room_id") {
		return nil, nil
	}
	id, err := reservations.ParseRoomID(query.Get("room_id"))
	if err != nil {
		return nil, reservationProblem(err)
	}
	return &id, nil
}

func formatInstant(instant time.Time) string {
	_, offsetSeconds := instant.Zone()
	if offsetSeconds%int(time.Minute/time.Second) != 0 {
		return instant.UTC().Format(time.RFC3339)
	}
	return instant.Format(time.RFC3339)
}
