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
	switch {
	case errors.As(err, &validation):
		fields := make([]fieldError, 0, len(validation.Fields))
		for _, field := range validation.Fields {
			fields = append(fields, fieldError{Field: field.Field, Code: field.Code, Detail: field.Detail})
		}
		return &problem{category: requestInvalid, detail: "Correct the indicated fields.", fields: fields}
	case errors.Is(err, reservations.ErrPermissionRequired):
		return &problem{category: permissionRequired, detail: "This operation requires the admin role."}
	case errors.Is(err, reservations.ErrNotFound):
		return &problem{category: notFound, detail: "Select an existing room or resource."}
	case errors.Is(err, reservations.ErrRoomNameInUse):
		return &problem{category: roomNameInUse, detail: "Choose a name that is not used by an active room."}
	case errors.Is(err, reservations.ErrStorageUnavailable):
		return &problem{category: storageUnavailable, detail: "Storage is temporarily busy. Try again."}
	default:
		return err
	}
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
