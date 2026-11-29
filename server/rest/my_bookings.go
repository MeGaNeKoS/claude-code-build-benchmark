package rest

import (
	"net/http"
	"time"

	schedulingservice "roombooking/services/scheduling"
)

type myBookingResponse struct {
	bookingResponse
	RoomName string `json:"room_name"`
}

type myBookingsResponse struct {
	Bookings []myBookingResponse `json:"bookings"`
}

func myBookingsHandler(service *schedulingservice.Service, location *time.Location) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		bookings, err := service.MyBookings(r.Context(), callerFrom(r.Context()).ID)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusOK, myBookingsResponseFrom(bookings, location))
	}
}

func myBookingsResponseFrom(bookings []schedulingservice.BookingWithRoom, location *time.Location) myBookingsResponse {
	responses := make([]myBookingResponse, 0, len(bookings))
	for _, listed := range bookings {
		responses = append(responses, myBookingResponse{
			bookingResponse: bookingResponseFrom(listed.Booking, location),
			RoomName:        string(listed.RoomName),
		})
	}
	return myBookingsResponse{Bookings: responses}
}
