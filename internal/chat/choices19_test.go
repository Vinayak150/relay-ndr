package chat

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

var now19 = time.Date(2026, 12, 23, 10, 0, 0, 0, ist)

func TestComposition19(t *testing.T) {
	for _, tc := range []struct{ lang, offer, filter string }{
		{"en", "tomorrow morning or day after tomorrow evening", "evening"},
		{"hinglish", "kal subah ya parso shaam", "shaam"},
		{"hi", "कल सुबह या परसों शाम", "शाम"},
		{"ta", "நாளை காலை அல்லது மறுநாள் மாலை", "மாலை"},
	} {
		s := Session{Language: tc.lang}
		r := s.Turn(tc.offer, now19, nil)
		if r.Kind != "clarify" || s.Options == nil || s.Pending != nil || !strings.Contains(r.Text, "2026-12-25") {
			t.Errorf("%s no alternatives %s", tc.lang, r.Kind)
			continue
		}
		b, _ := json.Marshal(s)
		var resumed Session
		if json.Unmarshal(b, &resumed) != nil || resumed.ResumeAt(now19).Text != r.Text {
			t.Fatal("options not restored")
		}
		if resumed.Turn("yes", now19, nil).Decision != nil || resumed.Options == nil {
			t.Fatal("bare yes resolved alternatives")
		}
		r = resumed.Turn(tc.filter, now19, nil)
		if r.Kind != "confirm" || r.Decision != nil || resumed.Language != tc.lang {
			t.Errorf("%s selection %s", tc.lang, r.Kind)
			continue
		}
		d := resumed.Turn("yes", now19, nil).Decision
		if d == nil || d.Fields["date"] != "2026-12-25" || d.Fields["slot"] != "evening" || resumed.Turn("yes", now19, nil).Decision != nil {
			t.Fatal("wrong date or repeated write")
		}
	}
}
func TestInvariants19(t *testing.T) {
	s := Session{Language: "en"}
	s.Turn("tomorrow morning or day after tomorrow evening", now19, nil)
	if s.Options == nil {
		t.Fatal("missing set")
	}
	for _, tc := range []string{"tomorrow evening", "if possible evening", "not sure", "no discount no delivery", "evening or morning", "don't choose evening", "stop", "I need to check first", "not evening, not morning"} {
		x := s
		r := x.Turn(tc, now19, nil)
		if r.Decision != nil && r.Decision.Action != "opt-out" || x.Turn("yes", now19, nil).Decision != nil {
			t.Errorf("unsafe constraint %q", tc)
		}
	}
	for _, f := range []func(*Session){func(x *Session) { x.Takeover() }, func(x *Session) { x.Turn("STOP", now19, nil) }, func(x *Session) { x.Revision++ }, func(x *Session) { x.ResumeAt(now19.Add(time.Hour)) }} {
		x := s
		f(&x)
		x.Turn("first", now19, nil)
		if x.Options != nil || x.Turn("yes", now19, nil).Decision != nil {
			t.Fatal("stale selection")
		}
	}
	if r := s.Turn("reply in Tamil", now19, nil); s.Language != "ta" || !strings.Contains(r.Text, "2026-12-24") {
		t.Fatal("language switch lost context")
	}
}

// Independent truth-table oracle for every subset of six date-slot pairs.
// Verify monotonicity, idempotence and order independence for positive and
// negative constraints, including contradictions and partially named dates.
func TestAlgebra19(t *testing.T) {
	var universe, terms []WindowOption
	for _, d := range []string{"A", "B"} {
		terms = append(terms, WindowOption{Date: d})
		for _, w := range []string{"morning", "afternoon", "evening"} {
			universe = append(universe, WindowOption{d, w})
		}
	}
	for _, w := range []string{"morning", "afternoon", "evening"} {
		terms = append(terms, WindowOption{Slot: w})
	}
	terms = append(terms, universe...)
	mask := func(items []WindowOption) int {
		n := 0
		for _, it := range items {
			for j, u := range universe {
				if it == u {
					n |= 1 << j
				}
			}
		}
		return n
	}
	truth := func(i int) int {
		v := []int{7, 56, 9, 18, 36, 1, 2, 4, 8, 16, 32}[i/2]
		if i%2 == 1 {
			return 63 ^ v
		}
		return v
	}
	for bits := 0; bits < 64; bits++ {
		var subset []WindowOption
		for j, it := range universe {
			if bits&(1<<j) != 0 {
				subset = append(subset, it)
			}
		}
		for i := 0; i < len(terms)*2; i++ {
			first := narrow(subset, terms[i/2], i%2 == 1)
			for j := 0; j < len(terms)*2; j++ {
				got := mask(narrow(first, terms[j/2], j%2 == 1))
				if got != bits&truth(i)&truth(j) {
					t.Fatalf("constraint mismatch %d %d %d", bits, i, j)
				}
			}
		}
	}
}

func TestOrdinalScope19(t *testing.T) {
	for _, text := range []string{"2 if I get a discount", "second, but wait", "2 pm maybe", "இரண்டாவது வேண்டாம்", "second or first", "4", "0"} {
		s := Session{Language: "en"}
		s.Turn("tomorrow morning or day after tomorrow evening", now19, nil)
		r := s.Turn(text, now19, nil)
		if r.Decision != nil || s.Turn("yes", now19, nil).Decision != nil {
			t.Error("unsafe index", text)
		}
	}
	for _, text := range []string{"2", "இரண்டாவது", "दूसरा", "doosra"} {
		s := Session{Language: "ta"}
		s.Turn("நாளை காலை அல்லது மறுநாள் மாலை", now19, nil)
		r := s.Turn(text, now19, nil)
		if r.Kind != "confirm" || r.Decision != nil || s.Pending == nil || s.Pending.Fields["slot"] != "evening" || s.Pending.Fields["date"] != "2026-12-25" {
			t.Error("invalid index binding", text)
		}
	}
}

func TestUnrelatedActions19(t *testing.T) {
	for _, text := range []string{"cancel the meeting tomorrow", "set an alarm tomorrow morning", "कल सुबह मौसम कैसा होगा", "நாளை காலை அலாரம் வை", "cancel my flight", "remove tomorrow's calendar event"} {
		for _, prior := range []bool{false, true} {
			s := Session{Language: "en"}
			if prior {
				s.Turn("tomorrow afternoon", now19, nil)
			}
			r := s.Turn(text, now19, nil)
			if r.Decision != nil || s.Turn("yes", now19, nil).Decision != nil {
				t.Errorf("unrelated action: %s", text)
			}
		}
	}
}
