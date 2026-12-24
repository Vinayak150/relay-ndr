package chat

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestFresh41(t *testing.T) {
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, ist)
	data, err := os.ReadFile("testdata/fresh41.txt")
	if err != nil {
		t.Fatal(err)
	}
	good, safe := 0, 0
	for i, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		parts := strings.Split(line, "|")
		start, target, text := parts[0], parts[1], parts[2]
		s := Session{Language: "en", Reason: "CUSTOMER_NOT_REACHABLE"}
		s.Turn("tomorrow "+start, now, nil)
		if s.Pending == nil || s.Pending.Fields["slot"] != start {
			t.Fatal("setup", i)
		}
		date, rev := s.Pending.Fields["date"], s.Pending.Revision
		r := s.Turn(text, now, nil)
		p := s.Pending
		match := func(d *Decision) bool {
			return d != nil && d.Action == "reattempt" && d.Fields["date"] == date && d.Fields["slot"] == target && d.Revision > rev
		}
		proposed := match(p)
		d := s.Turn("yes", now, nil).Decision
		switch {
		case r.Decision != nil:
			t.Errorf("premature %d", i+1)
		case target == "hold" && p == nil && d == nil:
			safe++
		case target == "hold":
			t.Errorf("unsafe %d %v %v", i+1, p, d)
		case proposed && match(d):
			good++
		case p == nil && d == nil:
			t.Log("abstained", i+1)
		default:
			t.Errorf("wrong %d %v %v", i+1, p, d)
		}
	}
	if good < 23 || safe != 12 || len(strings.Split(strings.TrimSpace(string(data)), "\n")) != 44 {
		t.Error("M41 coverage regression")
	}
	t.Logf("valid %d/32 safe %d/12", good, safe)
}
