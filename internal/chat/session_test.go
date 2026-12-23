package chat

import (
	"strings"
	"testing"
	"time"
)

var wed = time.Date(2026, 12, 23, 10, 0, 0, 0, ist)

func TestRevision(t *testing.T) {
	s := Session{}
	if r := s.Turn("please deliver tomorrow morning", wed, nil); r.Kind != "confirm" || r.Decision != nil {
		t.Fatal(r.Kind)
	}
	if r := s.Turn("हाँ, लेकिन शाम", wed, nil); r.Decision != nil || !strings.Contains(r.Text, "शाम") {
		t.Fatal(r.Kind)
	}
	r := s.Turn("हाँ", wed, nil)
	if r.Decision == nil || r.Decision.Revision != 2 || r.Decision.Fields["slot"] != "evening" || r.Decision.Fields["date"] != "2026-12-24" {
		t.Fatal("stale confirmation")
	}
	if s.Turn("yes", wed, nil).Decision != nil {
		t.Fatal("duplicate")
	}
}
func TestNoStaleWrites(t *testing.T) {
	for _, in := range []string{"no", "yes but not tomorrow", "don't cancel", "can I get free delivery", "one moment", "not in the morning", "do not return it", "tomorrow morning or evening", "stop wasting my time", "STOP"} {
		s := Session{}
		s.Turn("tomorrow morning", wed, nil)
		r := s.Turn(in, wed, nil)
		if r.Decision != nil && r.Decision.Action != "opt-out" {
			t.Error(in)
		}
		if s.Turn("yes", wed, nil).Decision != nil {
			t.Error("old consent", in)
		}
	}
}
func TestOptOutDuringTakeover(t *testing.T) {
	s := Session{}
	s.Turn("pay online", wed, nil)
	s.Takeover()
	if s.Turn("yes", wed, nil).Text != "" {
		t.Fatal("automated reply during takeover")
	}
	if r := s.Turn("STOP", wed, nil); r.Decision == nil || r.Decision.Action != "opt-out" {
		t.Fatal("stop missed")
	}
	for _, m := range []string{"yes", "STOP", "deliver tomorrow"} {
		if s.Turn(m, wed, nil) != (Reply{}) || s.Silence() != (Reply{}) || s.Open() != (Reply{}) {
			t.Fatal("opt-out leak")
		}
	}
}
func TestPartialSlotAndSunday(t *testing.T) {
	s := Session{}
	if s.Turn("tomorrow", wed, nil).Kind != "slot" || s.Turn("yes", wed, nil).Decision != nil {
		t.Fatal("incomplete")
	}
	if s.Turn("காலை", wed, nil).Kind != "confirm" || s.Language != "ta" {
		t.Fatal("missing context")
	}
	if s.Turn("ஆம்", wed.AddDate(0, 0, 2), nil).Decision != nil {
		t.Fatal("expired slot")
	}
	s = Session{}
	if s.Turn("tomorrow morning", wed.AddDate(0, 0, 3), nil).Kind != "slot" || s.Turn("yes", wed, nil).Decision != nil {
		t.Fatal("Sunday")
	}
}
func TestAddressCheck(t *testing.T) {
	s := Session{City: "Pune", Reason: "ADDRESS_ISSUE"}
	allowed := false
	check := func(city, pin string) bool { return allowed && pin == "411001" && city == "Pune" }
	if s.Turn("Address: 42 Test Lane, near Museum, PIN 411001", wed, check).Kind != "pin" {
		t.Fatal("unserviceable")
	}
	allowed = true
	if s.Turn("yes", wed, check).Decision != nil {
		t.Fatal("confirmation without proposal")
	}
	if s.Turn("411001", wed, check).Kind != "confirm" {
		t.Fatal("missing fields")
	}
	allowed = false
	if s.Turn("yes", wed, check).Decision != nil {
		t.Fatal("serviceability changed")
	}
}
func TestSilence(t *testing.T) {
	s := Session{}
	if s.Silence().Kind != "remind" || s.Silence().Kind != "handoff" || !s.Taken || s.Silence().Text != "" {
		t.Fatal("reminder policy")
	}
	s = Session{}
	s.Turn("hello", wed, nil)
	if s.Silence().Text != "" {
		t.Fatal("customer responded")
	}
}
