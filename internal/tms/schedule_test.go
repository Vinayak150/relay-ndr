package tms

import (
	"testing"
	"time"
)

func TestSlotBoundaries(t *testing.T) {
	now := time.Date(2026, 12, 23, 18, 30, 0, 0, time.UTC)
	for _, c := range []struct {
		date, slot string
		ok         bool
	}{
		{"2026-12-23", "evening", false}, {"2026-12-24", "morning", true},
		{"2026-12-25", "afternoon", true}, {"2026-12-26", "evening", true},
		{"2026-12-27", "morning", false}, {"2026-12-28", "morning", false},
		{"2026-12-24", "night", false}, {"2026-12-32", "evening", false}} {
		if ValidSlot(now, c.date, c.slot) != c.ok {
			t.Errorf("%+v", c)
		}
	}
	if !ValidSlot(now.Add(-time.Second), "2026-12-23", "evening") {
		t.Fatal("before midnight IST")
	}
	if !ValidSlot(now.AddDate(0, 0, 6), "2027-01-02", "morning") {
		t.Fatal("three-day year rollover")
	}
}
