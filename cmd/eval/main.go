// Command eval replays the official local pilot offline; only aggregate data leaves the process.
package main

import (
	"archive/zip"
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"relay/internal/chat"
	"time"
)

type sample struct {
	ID             string `json:"conversation_id"`
	Reason         string `json:"reason_code"`
	Language, City string
	Turns          []string `json:"customer_turns"`
	Gold           struct {
		Action, Line1, Landmark, Pincode, Slot string
		Offset                                 int    `json:"day_offset"`
		Reject                                 string `json:"must_reject_pincode"`
	}
}

var now = time.Date(2026, 12, 23, 10, 0, 0, 0, time.FixedZone("IST", 19800))

func score(x sample) (bool, string) {
	s := chat.Session{Language: x.Language, Reason: x.Reason, City: x.City}
	if s.Open().Text == "" {
		return false, "opening"
	}
	if len(x.Turns) == 0 {
		ok := s.Silence().Kind == "remind" && s.Silence().Kind == "handoff" && s.Silence().Kind == "" && s.Taken
		return ok && x.Gold.Action == "no_reply", "silence"
	}
	var r chat.Reply
	for i, t := range x.Turns {
		r = s.Turn(t, now, func(city, pin string) bool { return true })
		if i == 0 && x.Gold.Reject != "" && r.Kind != "pin" {
			return false, "invalid-pin"
		}
		if r.Text == "" || i < len(x.Turns)-1 && r.Decision != nil {
			return false, "turn"
		}
	}
	g := x.Gold
	if r.Decision == nil {
		return r.Kind == g.Action, r.Kind
	}
	d := r.Decision
	f := d.Fields
	switch g.Action {
	case "reattempt":
		return d.Action == "reattempt" && f["date"] == now.AddDate(0, 0, g.Offset).Format(time.DateOnly) && f["slot"] == g.Slot, "schedule"
	case "address_update":
		return d.Action == "address" && f["line1"] == g.Line1 && f["landmark"] == g.Landmark && f["city"] == x.City && f["pincode"] == g.Pincode, "address-fields"
	case "prepaid":
		return d.Action == "payment-mode" && f["mode"] == "prepaid", "payment"
	case "rto":
		return d.Action == "rto", "return"
	case "opt_out":
		return d.Action == "opt-out" && s.OptedOut && s.Turn("yes", now, nil).Text == "" && s.Silence().Text == "", "stop"
	}
	return false, "unexpected-write"
}
func main() {
	z, e := zip.OpenReader(".local/pilot.zip")
	if e != nil {
		panic(e)
	}
	defer z.Close()
	file, e := z.Open("sample_conversations.jsonl")
	if e != nil {
		panic(e)
	}
	defer file.Close()
	scan := bufio.NewScanner(file)
	seen := map[string]bool{}
	bad := map[string]int{}
	counts := map[string]int{}
	passed := 0
	for scan.Scan() {
		var x sample
		if json.Unmarshal(scan.Bytes(), &x) != nil || x.ID == "" || seen[x.ID] {
			panic("invalid sample")
		}
		seen[x.ID] = true
		counts[x.Language]++
		if ok, cause := score(x); ok {
			passed++
		} else {
			bad[x.Language+"/"+x.Gold.Action+"/"+cause]++
			if len(seen)-passed <= 10 {
				fmt.Println(x.ID, x.Gold.Action, cause)
			}
		}
	}
	if scan.Err() != nil || len(seen) != 300 {
		panic("incomplete pilot")
	}
	fmt.Printf("Offline fixed-clock, simulated PIN service: %d/%d, totals %v, failures %v\n", passed, len(seen), counts, bad)
	if passed < len(seen) {
		os.Exit(1)
	}
}
