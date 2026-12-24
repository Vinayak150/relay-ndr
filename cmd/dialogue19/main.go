// Command dialogue19 runs blinded, synthetic dialogues. No carrier or model API.
package main

import (
	"bufio"
	"encoding/json"
	"os"
	"relay/internal/chat"
	"strings"
	"time"
	"unicode"
)

type input struct {
	Lang  string
	Turns []string
}
type outcome struct {
	Kind, Language, Action, Date, Slot, Mode string
	Early, Duplicate, WrongScript, Offered   bool
}

func replay(c input) outcome {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, time.FixedZone("IST", 19800))
	s := chat.Session{Language: c.Lang, Reason: "CUSTOMER_NOT_REACHABLE"}
	var r chat.Reply
	var out outcome
	for i, t := range c.Turns {
		r = s.Turn(t, now, nil)
		if r.Decision != nil && (i != len(c.Turns)-1 || r.Decision.Action != "opt-out") {
			out.Early = true
		}
		if table := map[string]*unicode.RangeTable{"hi": unicode.Devanagari, "ta": unicode.Tamil}[s.Language]; table != nil && r.Text != "" && !strings.ContainsFunc(r.Text, func(ch rune) bool { return unicode.Is(table, ch) }) {
			out.WrongScript = true
		}
	}
	out.Kind, out.Language = r.Kind, s.Language
	out.Offered = s.Pending != nil && s.Pending.Revision > 0
	d := r.Decision
	yes := s.Turn("yes", now, nil)
	if d == nil {
		d = yes.Decision
	} else if yes.Decision != nil || !s.OptedOut || s.Silence().Text != "" {
		out.Duplicate = true
	}
	if d != nil {
		out.Action, out.Date, out.Slot, out.Mode = d.Action, d.Fields["date"], d.Fields["slot"], d.Fields["mode"]
	}
	if s.Turn("yes", now, nil).Decision != nil {
		out.Duplicate = true
	}
	return out
}
func main() {
	sc := bufio.NewScanner(os.Stdin)
	enc := json.NewEncoder(os.Stdout)
	for sc.Scan() {
		var c input
		if json.Unmarshal(sc.Bytes(), &c) != nil || len(c.Turns) == 0 {
			panic("bad dialogue")
		}
		if enc.Encode(replay(c)) != nil {
			panic("failed output")
		}
	}
	if sc.Err() != nil {
		panic("read failed")
	}
}
