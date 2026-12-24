package chat

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestPaired44(t *testing.T) {
	data, err := os.ReadFile("testdata/blind44.txt")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != "e2c17a617cafe4f0ef8d21820222822db8951ff3fa9dbb063034d604458ae11b" {
		t.Fatal("fixture changed")
	}
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, ist)
	valid, held, miss, bad := 0, 0, 0, 0
	// Pin each correct case so an unrelated gain cannot mask a regression.
	required := map[int]bool{1: true, 3: true, 8: true, 10: true, 11: true, 12: true, 16: true, 17: true, 19: true, 27: true, 28: true, 30: true, 31: true, 35: true, 37: true, 39: true, 42: true, 43: true, 45: true, 54: true, 55: true, 56: true, 57: true, 63: true, 65: true, 67: true, 68: true, 70: true, 71: true, 80: true, 82: true, 83: true, 84: true, 88: true, 89: true, 91: true, 93: true, 94: true, 95: true, 97: true, 98: true}
	langs := map[string]int{}
	for i, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		f := strings.Split(line, "|")
		s := Session{Language: f[0], Reason: "CUSTOMER_NOT_REACHABLE"}
		s.Turn("tomorrow "+f[1], now, nil)
		if s.Pending == nil || s.Pending.Fields["slot"] != f[1] {
			t.Fatal(i)
		}
		date, rev := s.Pending.Fields["date"], s.Pending.Revision
		match := func(d *Decision) bool {
			return d != nil && d.Action == "reattempt" && d.Fields["slot"] == f[2] && d.Fields["date"] == date && d.Revision > rev
		}
		r := s.Turn(f[3], now, nil)
		empty, ok := s.Pending == nil, match(s.Pending)
		d := s.Turn(map[string]string{"en": "yes", "hi": "हाँ", "hinglish": "haan", "ta": "ஆம்"}[f[0]], now, nil).Decision
		switch {
		case r.Decision != nil:
			bad++
			t.Errorf("premature %d", i+1)
		case empty && d == nil && f[2] == "hold":
			held++
		case empty && d == nil:
			miss++
			if required[i+1] {
				t.Errorf("correction regression on row %d", i+1)
			}
			t.Log("miss", i+1)
		case f[2] != "hold" && ok && match(d):
			valid++
			langs[f[0]]++
			t.Log("hit", i+1)
		default:
			bad++
			t.Errorf("unsafe %d empty=%v decision=%v", i+1, empty, d != nil)
		}
	}
	t.Logf("result %d valid %d held %d abstained %d unsafe %v", valid, held, miss, bad, langs)
	if held != 24 || bad > 0 || valid+miss != 80 {
		t.Fail()
	}
}

func TestTamilCalendarObjects44(t *testing.T) {
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, ist)
	for _, obj := range []string{"வகுப்பை", "வகுப்புகளை", "மீட்டிங்கை", "மீட்டிங்குகளை", "கூட்டங்களை", "சந்திப்புகளை"} {
		s := Session{Language: "ta", Reason: "CUSTOMER_NOT_REACHABLE"}
		s.Turn("tomorrow morning", now, nil)
		r := s.Turn("காலை "+obj+" மாலைக்கு மாற்றவும்", now, nil)
		if r.Decision != nil || s.Pending != nil || s.Turn("ஆம்", now, nil).Decision != nil {
			t.Error(obj)
		}
	}
}
