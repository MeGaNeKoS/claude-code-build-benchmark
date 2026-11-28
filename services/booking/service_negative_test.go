package booking

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestCreateRoomReportsEveryFailingFieldInOrderAndSkipsStore(t *testing.T) {
	store := &fakeStore{}
	service := newTestService(store)
	hours := OpeningHours{time.Friday: {Open: 8, Close: 8}, time.Wednesday: {Open: 18, Close: 8}}
	_, err := service.CreateRoom(context.Background(), roomInput("", 0, hours))
	var validation *ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("CreateRoom error = %v, want *ValidationError", err)
	}
	want := []FieldProblem{
		{Field: "name", Code: "name_length"},
		{Field: "capacity", Code: "capacity_range"},
		{Field: "opening_hours.wednesday", Code: "invalid_hours"},
		{Field: "opening_hours.friday", Code: "invalid_hours"},
	}
	if !reflect.DeepEqual(validation.Fields, want) {
		t.Fatalf("problems = %+v, want %+v", validation.Fields, want)
	}
	if store.createCalls != 0 {
		t.Fatalf("store CreateRoom calls = %d, want 0", store.createCalls)
	}
}

func TestCreateRoomReturnsErrRoomNameTakenFromStore(t *testing.T) {
	store := &fakeStore{createErr: ErrRoomNameTaken}
	_, err := newTestService(store).CreateRoom(context.Background(), roomInput("Lab", 10, validHours))
	if !errors.Is(err, ErrRoomNameTaken) {
		t.Fatalf("CreateRoom error = %v, want %v", err, ErrRoomNameTaken)
	}
}

func TestRoomReturnsErrRoomNotFoundForUnknownID(t *testing.T) {
	store := &fakeStore{rooms: []Room{{ID: "room-1", Name: "Lab"}}}
	_, err := newTestService(store).Room(context.Background(), "room-9")
	if !errors.Is(err, ErrRoomNotFound) {
		t.Fatalf("Room error = %v, want %v", err, ErrRoomNotFound)
	}
}
