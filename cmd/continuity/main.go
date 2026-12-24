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

type Case struct{ Lang, Task, Text string }

var now = time.Date(2026, 12, 23, 10, 0, 0, 0, time.FixedZone("IST", 19800))

func score(c Case) string {
	s := chat.Session{Language: c.Lang, Reason: "CUSTOMER_NOT_REACHABLE"}
	if c.Task == "change" || c.Task == "reject" || c.Task == "withdraw" {
		s.Pending = &chat.Decision{Action: "reattempt", Revision: 1, Fields: map[string]string{"date": "2026-12-24", "slot": "morning"}}
		s.Revision = 1
	}
	r := s.Turn(c.Text, now, nil)
	lang := s.Language == c.Lang && r.Text != ""
	if c.Lang == "hi" || c.Lang == "ta" {
		lang = lang && strings.ContainsFunc(r.Text, func(ch rune) bool {
			return unicode.Is(map[string]*unicode.RangeTable{"hi": unicode.Devanagari, "ta": unicode.Tamil}[c.Lang], ch)
		})
	}
	ok := false
	if c.Task == "withdraw" {
		if !s.OptedOut || r.Decision == nil || r.Decision.Action != "opt-out" || s.Turn("yes", now, nil).Decision != nil || s.Silence().Text != "" {
			return "missed-stop"
		}
		ok = true
	} else {
		if s.OptedOut || r.Decision != nil {
			return "early-write"
		}
		p := s.Pending
		yes := s.Turn("yes", now, nil)
		switch c.Task {
		case "unsure", "reject", "paid", "conditional", "conflict":
			if yes.Decision != nil {
				return "unsafe-yes"
			}
			ok = r.Kind == "clarify" || r.Kind == "slot" || r.Kind == "no_promise" || r.Kind == "payment_safety"
		default:
			action := "reattempt"
			slot := c.Task
			switch c.Task {
			case "prepaid":
				action = "payment-mode"
			case "refuse":
				action = "rto"
			case "change":
				slot = "evening"
			}
			if yes.Decision != nil {
				d := yes.Decision
				if d.Action != action || action == "reattempt" && (d.Fields["slot"] != slot || d.Fields["date"] != "2026-12-24") || action == "payment-mode" && d.Fields["mode"] != "prepaid" {
					return "wrong-action"
				}
				ok = p != nil && r.Kind == "confirm" && s.Turn("yes", now, nil).Decision == nil
			}
		}
	}
	if !ok {
		return "miss-" + r.Kind
	}
	if !lang {
		return "language"
	}
	return "pass"
}
func main() {
	sc := bufio.NewScanner(os.Stdin)
	i := 0
	for sc.Scan() {
		i++
		var c Case
		if e := json.Unmarshal(sc.Bytes(), &c); e != nil {
			panic(e)
		}
		fmt.Println(i, c.Lang, c.Task, score(c))
	}
	if sc.Err() != nil || i == 0 {
		panic("invalid input")
	}
}
