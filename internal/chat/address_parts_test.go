package chat

import (
	"testing"
	"time"
)

func TestAddressParts(t *testing.T) {
	now := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
	check := func(city, pin string) bool { return city == "Pune" && pin == "411001" }
	for _, tc := range []struct {
		messages []string
		want     bool
	}{
		{[]string{"do not use 411001", "Address: 22 Sample Lane, near Sample Park"}, false},
		{[]string{"Address: 22 Sample Lane, 411001", "लैंडमार्क: Sample Park"}, true},
		{[]string{"Address: 22 Sample Lane, 411001", "அடையாளம்: Sample Park"}, true},
		{[]string{"Address: 22 Sample Lane, near Sample Park", "411001"}, true},
		{[]string{"411001", "Address: 22 Sample Lane, near Sample Park"}, true},
		{[]string{"Address: 22 Sample Lane, 411001", "Landmark: Sample Park"}, true},
		{[]string{"Address: 22 Sample Lane, near Sample Park, 411001", "Address: 99 Other Road, 411001"}, false},
		{[]string{"Address: 22 Sample Lane, near Sample Park, 411001", "do not use 411001"}, false},
		{[]string{"Address: 22 Sample Lane, near Sample Park, 411001", "411001 or 411002"}, false},
	} {
		s := Session{Language: "en", City: "Pune", Reason: "ADDRESS_ISSUE"}
		for _, m := range tc.messages {
			if s.Turn(m, now, check).Decision != nil {
				t.Fatal("premature write")
			}
		}
		d := s.Turn("yes", now, check).Decision
		if (d != nil) != tc.want || d != nil && (d.Action != "address" || d.Fields["line1"] != "22 Sample Lane" || d.Fields["landmark"] != "Sample Park" || d.Fields["pincode"] != "411001") {
			t.Errorf("%v: got %v", tc.messages, d)
		}
	}
}
