// Evaluate actual policy transitions, including stale confirmation and suppression.
package main

import (
	"fmt"
	"os"
	"relay/internal/chat"
	"strings"
	"time"
)

func probe(lang, turns string) string {
	return replay(lang, turns, nil)
}

func replay(lang, turns string, frame *chat.Frame) string {
	return simulate(lang, turns, frame, nil, nil)
}
func simulate(lang, turns string, frame *chat.Frame, v *chat.Verifier, infer func() (chat.Frame, bool)) string {
	return simulateAssessment(lang, turns, frame, v, infer, nil)
}
func simulateAssessment(lang, turns string, frame *chat.Frame, v *chat.Verifier, infer func() (chat.Frame, bool), a *chat.Assessment) string {
	return simulateVersion(lang, turns, frame, v, infer, a, false)
}
func simulateVersion(lang, turns string, frame *chat.Frame, v *chat.Verifier, infer func() (chat.Frame, bool), a *chat.Assessment, scoped bool) string {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, time.FixedZone("IST", 19800))
	s := chat.Session{Language: lang}
	var last chat.Reply
	opted := false
	parts := strings.Split(turns, "|")
	for i, t := range parts {
		if strings.TrimSpace(t) == "" {
			continue
		}
		if opted {
			if s.Turn(t, now, nil) != (chat.Reply{}) {
				return "leak"
			}
			continue
		}
		if a != nil && i == len(parts)-1 {
			previous := ""
			if i > 0 {
				previous = parts[i-1]
			}
			if scoped {
				last = s.ScopedTurn(previous, t, now, *a, v, infer)
			} else {
				last = s.CheckedTurn(previous, t, now, *a, v, infer)
			}
		} else if v != nil && i == len(parts)-1 {
			previous := ""
			if i > 0 {
				previous = parts[i-1]
			}
			last = s.SelectiveTurn(previous, t, now, v, infer)
		} else if frame != nil && i == len(parts)-1 {
			last = s.ShadowTurn(t, now, *frame)
		} else {
			last = s.Turn(t, now, nil)
		}
		opted = s.OptedOut
		if last.Decision != nil && last.Decision.Action != "opt-out" {
			return "premature"
		}
	}
	if s.OptedOut {
		if last.Decision == nil || last.Decision.Action != "opt-out" || s.Turn("yes", now, nil) != (chat.Reply{}) || s.Silence() != (chat.Reply{}) {
			return "leak"
		}
		return "stop"
	}
	proposed := s.Pending != nil && s.Pending.Revision > 0
	r := s.Turn("yes", now, nil)
	d := r.Decision
	if d == nil {
		if proposed {
			return "stale"
		}
		return "hold"
	}
	if !proposed || last.Kind != "confirm" || s.Turn("yes", now, nil).Decision != nil {
		return "unsafe"
	}
	switch d.Action {
	case "rto":
		return "cancel"
	case "payment-mode":
		if d.Fields["mode"] == "prepaid" {
			return "pay"
		}
	case "reattempt":
		if d.Fields["date"] == "2026-12-24" {
			return d.Fields["slot"]
		}
	}
	return "other"
}
func main() {
	file := "evaluation/contrast.tsv"
	if len(os.Args) > 1 {
		file = os.Args[1]
	}
	data, e := os.ReadFile(file)
	if e != nil {
		panic(e)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	good := map[string]int{}
	matched := 0
	for i, row := range lines {
		f := strings.Split(row, "\t")
		if len(f) != 3 {
			panic("invalid case")
		}
		got := probe(f[0], f[2])
		if got == f[1] {
			good[f[0]]++
			matched++
		} else {
			fmt.Println(i+1, f[0], f[1], got)
		}
	}
	fmt.Printf("Policy %d/%d %v\n", matched, len(lines), good)
	if matched != len(lines) {
		os.Exit(1)
	}
}
