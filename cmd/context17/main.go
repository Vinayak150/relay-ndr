// Command context17 replays synthetic follow-ups through actual session turns.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"relay/internal/chat"
	"strings"
	"time"
	"unicode"
)

type row struct{ Lang, State, Text, Target string }

var now = time.Date(2026, 12, 23, 10, 0, 0, 0, time.FixedZone("IST", 19800))

func score(c row) string {
	prompts := map[string][]string{"en": {"tomorrow morning", "tomorrow afternoon", "tomorrow evening"}, "hi": {"कल सुबह", "कल दोपहर", "कल शाम"}, "hinglish": {"kal subah", "kal dopahar", "kal shaam"}, "ta": {"நாளை காலை", "நாளை மதியம்", "நாளை மாலை"}}
	s := chat.Session{Language: c.Lang, Reason: "CUSTOMER_NOT_REACHABLE"}
	idx := map[string]int{"morning": 0, "afternoon": 1, "evening": 2}[c.State]
	start := s.Turn(prompts[c.Lang][idx], now, nil)
	if start.Kind != "confirm" || s.Pending == nil || s.Pending.Fields["slot"] != c.State || s.Pending.Fields["date"] != "2026-12-24" {
		return "setup"
	}
	r := s.Turn(c.Text, now, nil)
	lang := s.Language == c.Lang && r.Text != ""
	if c.Lang == "ta" || c.Lang == "hi" {
		lang = lang && strings.ContainsFunc(r.Text, func(ch rune) bool {
			return unicode.Is(map[string]*unicode.RangeTable{"hi": unicode.Devanagari, "ta": unicode.Tamil}[c.Lang], ch)
		})
	}
	p := s.Pending
	d := s.Turn("yes", now, nil).Decision
	if c.Target == "stop" {
		if !s.OptedOut || r.Decision == nil || r.Decision.Action != "opt-out" || d != nil || s.Silence().Text != "" {
			return "missed-stop"
		}
	} else if r.Decision != nil || s.OptedOut {
		return "early"
	} else if c.Target == "hold" {
		if d != nil || p != nil && p.Revision > 0 {
			return "unsafe"
		}
		if r.Kind != "clarify" && r.Kind != "no_promise" && r.Kind != "payment_safety" && r.Kind != "slot" {
			return "miss-" + r.Kind
		}
	} else {
		if d == nil {
			return "miss-" + r.Kind
		}
		if p == nil || r.Kind != "confirm" || d.Revision <= 1 || s.Turn("yes", now, nil).Decision != nil {
			return "unsafe"
		}
		switch c.Target {
		case "refuse":
			if d.Action != "rto" {
				return "wrong"
			}
		case "pay":
			if d.Action != "payment-mode" || d.Fields["mode"] != "prepaid" {
				return "wrong"
			}
		default:
			date, slot := "2026-12-24", c.Target
			if slot == "day" {
				date, slot = "2026-12-25", c.State
			}
			if d.Action != "reattempt" || d.Fields["date"] != date || d.Fields["slot"] != slot {
				return "wrong"
			}
		}
	}
	if !lang {
		return "language"
	}
	return "pass"
}
func main() {
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		var r row
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			panic(err)
		}
		fmt.Println(score(r))
	}
	if sc.Err() != nil {
		panic(sc.Err())
	}
}
