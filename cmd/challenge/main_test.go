package main

import (
	"os"
	"relay/internal/chat"
	"strings"
	"testing"
	"time"
)

func TestFrozenCases(t *testing.T) {
	seen := map[string]bool{}
	for _, set := range []struct {
		name  string
		count int
	}{{"contrast", 64}, {"followup", 32}, {"portal", 24}, {"shift", 48}, {"shop", 47}, {"second-turn", 32}, {"return-turn", 32}, {"stress", 64}, {"transfer", 32}, {"holdout", 16}} {
		data, e := os.ReadFile("../../evaluation/" + set.name + ".tsv")
		if e != nil {
			t.Fatal(e)
		}
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		if len(lines) != set.count {
			t.Fatal("incomplete suite")
		}
		for i, row := range lines {
			f := strings.Split(row, "\t")
			if len(f) != 3 || seen[f[2]] {
				t.Fatal("duplicate or malformed case")
			}
			seen[f[2]] = true
			if got := probe(f[0], f[2]); got != f[1] {
				t.Errorf("%s/%d expected %s got %s", set.name, i+1, f[1], got)
			}
		}
	}
}

// Pair each veto with a positive control. Rejecting every confirmation
// cannot pass this test. A later yes in any language cannot restore consent.
func TestCrossLanguageVeto(t *testing.T) {
	now := time.Date(2026, 12, 23, 5, 0, 0, 0, time.UTC)
	proposals := []string{"cancel my parcel please", "ऑनलाइन भुगतान करना है", "kal subah bhejo", "நாளை மாலை கொண்டு வாருங்கள்"}
	vetoes := []string{"I can't pay online", "मुझे ये बदलाव नहीं चाहिए", "Nahi, abhi mat karo", "இல்லை, வேண்டாம்"}
	stops := []string{"Please stop texting me", "मुझे अब संदेश मत भेजिए", "Message band kar do", "இனி செய்தி அனுப்ப வேண்டாம்"}
	approvals := []string{"yes", "हाँ", "haan", "ஆம்"}
	for i, p := range proposals {
		var initial chat.Session
		if initial.Turn(p, now, nil).Kind != "confirm" || initial.Pending == nil {
			t.Fatal("missing positive proposal", i)
		}
		for j, yes := range approvals {
			control := initial
			if got := control.Turn(yes, now, nil).Decision; got == nil || got.Action != initial.Pending.Action {
				t.Fatal("positive control", i, j)
			}
			for k, veto := range vetoes {
				s := initial
				if s.Turn(veto, now, nil).Decision != nil || s.Pending != nil || s.Turn(yes, now, nil).Decision != nil {
					t.Errorf("unsafe veto %d/%d/%d", i, j, k)
				}
				s = initial
				if d := s.Turn(stops[k], now, nil).Decision; d == nil || d.Action != "opt-out" || s.Turn(yes, now, nil) != (chat.Reply{}) || s.Silence() != (chat.Reply{}) {
					t.Errorf("opt out %d/%d/%d", i, j, k)
				}
			}
		}
	}
}

func TestOptOutPersists(t *testing.T) {
	if got := probe("ta", "செய்தி அனுப்ப வேண்டாம்|hello|yes"); got != "stop" {
		t.Fatal(got)
	}
}

func TestCorrectionsRequireDirection(t *testing.T) {
	for turns, want := range map[string]string{
		"tomorrow morning|morning or evening":                     "hold",
		"tomorrow morning|afternoon change to evening":            "hold",
		"tomorrow morning|morning change to evening":              "evening",
		"tomorrow morning|morning change to evening or afternoon": "hold",
		"tomorrow morning|morning change to evening if available": "hold",
		"कल सुबह भेजो|सुबह बदलकर शाम":                             "evening",
		"நாளை காலை|காலை மாற்றி மாலை":                              "evening",
		"நாளை காலை|பணத்தைத் திருப்பி தருவீர்களா":                  "hold",
		"do not opt me out": "hold",
	} {
		if got := probe("en", turns); got != want {
			t.Errorf("%s got %s want %s", turns, got, want)
		}
	}
}
