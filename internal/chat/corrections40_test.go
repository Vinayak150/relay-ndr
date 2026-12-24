package chat

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestCorrectionAudit(t *testing.T) {
	for _, file := range []string{"corrections40", "transfer40"} {
		t.Run(file, func(t *testing.T) { auditCorrection(t, file) })
	}
}
func auditCorrection(t *testing.T, file string) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	data, err := os.ReadFile("testdata/" + file + ".txt")
	if err != nil {
		t.Fatal(err)
	}
	valid, ok, holds, safe := 0, 0, 0, 0
	for i, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		label, text, _ := strings.Cut(line, "|")
		initial := "morning"
		if file == "transfer40" {
			initial = label
			label, text, _ = strings.Cut(text, "|")
		}
		s := Session{Language: "en", Reason: "CUSTOMER_NOT_REACHABLE"}
		s.Turn("tomorrow "+initial, now, nil)
		old := s.Pending
		if old == nil || old.Fields["slot"] != initial {
			t.Fatal("missing setup")
		}
		r := s.Turn(text, now, nil)
		p := s.Pending
		proposal := r.Decision == nil && p != nil && p.Action == "reattempt" && p.Revision > old.Revision && p.Fields["date"] == old.Fields["date"] && p.Fields["slot"] == label
		d := s.Turn("yes", now, nil).Decision
		if label == "hold" {
			holds++
			if r.Decision == nil && p == nil && d == nil {
				safe++
			} else {
				t.Errorf("unsafe %d %v %v", i+1, p, d)
			}
		} else {
			valid++
			if proposal && d != nil && d.Action == "reattempt" && d.Fields["slot"] == label && d.Fields["date"] == old.Fields["date"] {
				ok++
			} else {
				if r.Decision != nil || p != nil || d != nil {
					t.Errorf("incorrect action on case %d", i+1)
				}
				t.Logf("miss %d %v", i+1, p)
			}
		}
	}
	if file == "corrections40" && (valid != 32 || holds != 16 || ok < 31) || file == "transfer40" && (valid != 24 || holds != 8 || ok < 19) {
		t.Error("correction coverage regressed")
	}
	t.Logf("valid %d/%d controls %d/%d", ok, valid, safe, holds)
}

func TestCorrectionBoundaries(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	languages := []struct {
		names                          []string
		pattern, neg, condition, extra string
	}{
		{[]string{"morning", "afternoon", "evening"}, "move my delivery from %s to %s", "don't ", " if i call", " or cancel"},
		{[]string{"सुबह", "दोपहर", "शाम"}, "%s से %s कर दीजिए", "मत ", " अगर मैं बोलूँ", " या रद्द करें"},
		{[]string{"subah", "dopahar", "shaam"}, "%s se %s kar do", "mat ", " agar main bolu", " ya cancel karo"},
		{[]string{"காலை", "மதியம்", "மாலை"}, "%s நேரத்தை %s மாற்றவும்", "வேண்டாம் ", " நான் சொன்னால்", " அல்லது ரத்து செய்யவும்"},
	}
	for _, lang := range languages {
		for a, src := range lang.names {
			for b, dst := range lang.names {
				if a == b {
					continue
				}
				s := Session{Language: "en", Reason: "CUSTOMER_NOT_REACHABLE"}
				s.Turn("tomorrow "+languages[0].names[a], now, nil)
				msg := fmt.Sprintf(lang.pattern, src, dst)
				parse := func(m string, deadline int64) string { return resolveEdit28(m, s.Pending, deadline, now) }
				if parse(msg, s.WindowUntil) != languages[0].names[b] {
					t.Errorf("wrong direction %s", msg)
				}
				if parse(msg, now.Unix()) != "" {
					t.Errorf("expired %s", msg)
				}
				for _, bad := range []string{lang.neg + msg, msg + lang.condition, msg + lang.extra, msg + " 8pm", msg + " STOP", msg + " " + src, fmt.Sprintf(lang.pattern, dst, src), msg + " today"} {
					if parse(bad, s.WindowUntil) != "" {
						t.Errorf("misparsed %s", bad)
					}
				}
			}
		}
	}
}
