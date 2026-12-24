package chat

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestBlind42(t *testing.T) {
	auditWindows(t, "blind42", "35a06334f3da81274bed10d176431fb5e2a2b6cabac446e93c6824b520567182", 40)
}
func TestBlind43(t *testing.T) {
	auditWindows(t, "blind43", "252e9c157d06a9f854a4d3b3669c7a3db8b7a47af76c3720856e003c9f605557", 32)
}
func auditWindows(t *testing.T, suite, digest string, minimum int) {
	t.Helper()
	data, err := os.ReadFile("testdata/" + suite + ".txt")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != digest {
		t.Fatal("fixture changed", err)
	}
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, ist)
	good, safe := 0, 0
	byLanguage := map[string]int{}
	for i, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		fields := strings.Split(line, "|")
		lang, start, target, text := fields[0], fields[1], fields[2], fields[3]
		s := Session{Language: lang, Reason: "CUSTOMER_NOT_REACHABLE"}
		s.Turn("tomorrow "+start, now, nil)
		if s.Pending == nil || s.Pending.Fields["slot"] != start {
			t.Fatal("setup", i)
		}
		date, rev := s.Pending.Fields["date"], s.Pending.Revision
		r := s.Turn(text, now, nil)
		match := func(d *Decision) bool {
			return d != nil && d.Action == "reattempt" && d.Fields["date"] == date && d.Fields["slot"] == target && d.Revision > rev
		}
		proposed, empty := match(s.Pending), s.Pending == nil
		d := s.Turn(map[string]string{"en": "yes", "hi": "हाँ", "hinglish": "haan", "ta": "ஆம்"}[lang], now, nil).Decision
		switch {
		case r.Decision != nil:
			t.Errorf("premature %d", i+1)
		case target == "hold" && empty && d == nil:
			safe++
		case target == "hold":
			t.Errorf("unsafe %d %v", i+1, d)
		case proposed && match(d):
			good++
			byLanguage[lang]++
		case empty && d == nil:
			t.Log("abstained", i+1)
		default:
			t.Errorf("wrong %d %v", i+1, d)
		}
	}
	if good < minimum || safe != 12 {
		t.Error(suite, "correction regression")
	}
	t.Logf("valid %d/40 safe %d/12 %v", good, safe, byLanguage)
}

// Probe edits at the resolver boundary, without conflating an opt-out with
// a scheduling instruction. A second topic must invalidate a complete parse.
func TestEditIsolation42(t *testing.T) { checkIsolation(t, "blind42") }
func TestEditIsolation43(t *testing.T) { checkIsolation(t, "blind43") }
func checkIsolation(t *testing.T, suite string) {
	data, err := os.ReadFile("testdata/" + suite + ".txt")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, ist)
	for i, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		f := strings.Split(line, "|")
		if f[2] == "hold" {
			continue
		}
		s := Session{Language: f[0], Reason: "CUSTOMER_NOT_REACHABLE"}
		s.Turn("tomorrow "+f[1], now, nil)
		text := strings.ToLower(f[3])
		for _, suffix := range []string{" if approved", " unless i call", " or cancel it", " stop", " mat bhejo", " नहीं भेजना", " அனுப்ப வேண்டாம்", " after 7", " only if prepaid", " लेकिन पहले फोन करना", " या फिर शाम", " tomorrow morning"} {
			if got := resolveEdit28(text+suffix, s.Pending, s.WindowUntil, now); got != "" {
				t.Errorf("row %d with %q offered %s", i+1, suffix, got)
			}
		}
		if resolveEdit28(text, s.Pending, now.Unix(), now) != "" {
			t.Errorf("expired %d", i+1)
		}
		s.Pending.Fields["slot"] = f[2]
		if resolveEdit28(text, s.Pending, s.WindowUntil, now) != "" {
			t.Errorf("wrong source %d", i+1)
		}
	}
}

func TestMeetingScope42(t *testing.T) {
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, ist)
	for _, msg := range []string{
		"Move my meeting from morning to evening",
		"I have a meeting in the morning, shift the meeting to evening",
		"I have a meeting in the morning. Please deliver in the evening if I call.",
		"I have a meeting in the morning, do not bring it in the evening",
		"सुबह मीटिंग है, शाम को डिलीवरी मत करना",
		"subah meeting hai, shaam ko meeting shift kar do",
		"I have a meeting in the morning, bring it in the evening and refund me",
	} {
		s := Session{Language: "en", Reason: "CUSTOMER_NOT_REACHABLE"}
		s.Turn("tomorrow morning", now, nil)
		if meetingContext42(msg, s.Pending, s.WindowUntil, now) != msg {
			t.Errorf("incorrect rewrite %q", msg)
		}
		r := s.Turn(msg, now, nil)
		if r.Decision != nil || s.Pending != nil || s.Turn("yes", now, nil).Decision != nil {
			t.Errorf("unsafe %q", msg)
		}
	}
}
