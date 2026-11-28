package booking

import "testing"

func TestRoomNameKeyIsTheLowerCasedName(t *testing.T) {
	rows := []struct {
		label string
		name  string
		want  string
	}{
		{label: "capitalised ASCII", name: "Meeting", want: "meeting"},
		{label: "upper case ASCII", name: "MEETING", want: "meeting"},
		{label: "capitalised Unicode", name: "Ärger", want: "ärger"},
		{label: "lower case Unicode", name: "ärger", want: "ärger"},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			if got := RoomNameKey(row.name); got != row.want {
				t.Fatalf("RoomNameKey(%q) = %q, want %q", row.name, got, row.want)
			}
		})
	}
}
