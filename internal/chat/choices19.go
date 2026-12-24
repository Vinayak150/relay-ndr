package chat

import (
	"fmt"
	"relay/internal/tms"
	"strings"
	"time"
)

// WindowOptions is a disjunction of indivisible (date, slot) pairs.
// It is never an authorized Decision. Persist neither raw text nor scores.
type WindowOptions struct {
	Items    []WindowOption
	Until    int64
	Revision int
}
type WindowOption struct{ Date, Slot string }

func (o WindowOption) matches(q WindowOption) bool {
	return (q.Date == "" || q.Date == o.Date) && (q.Slot == "" || q.Slot == o.Slot)
}

// Positive constraints intersect the current domain; negative ones subtract.
// Never infer consent from the absence of a match.
func narrow(items []WindowOption, q WindowOption, negative bool) []WindowOption {
	var keep []WindowOption
	for _, v := range items {
		if v.matches(q) != negative {
			keep = append(keep, v)
		}
	}
	return keep
}

func (s Session) choiceQuestion() Reply {
	labels := []string{}
	for i, o := range s.Options.Items {
		labels = append(labels, fmt.Sprintf("%d) %s · %s", i+1, o.Date, s.say(o.Slot).Text))
	}
	return Reply{Kind: "clarify", Text: s.choose("Which delivery window should I use?", "Kaunsa delivery slot chahiye?", "डिलीवरी का कौन सा समय चुनें?", "எந்த நேரத்தில் டெலிவரி வேண்டும்?") + "\n" + strings.Join(labels, "\n")}
}

func (s Session) liveOptions(now time.Time) bool {
	x := s.Options
	if x == nil || x.Revision != s.Revision || s.Pending != nil || s.Taken || s.Closed || s.OptedOut || now.Unix() >= x.Until || len(x.Items) < 2 || len(x.Items) > 6 {
		return false
	}
	for _, o := range x.Items {
		if !tms.ValidSlot(now, o.Date, o.Slot) || !now.Before(expiry("", o.Date, o.Slot)) {
			return false
		}
	}
	return true
}

var choiceWords = strings.NewReplacer("day after tomorrow", "parso", "நாளை மறுநாள்", "மறுநாள்", "।", " , ", ",", " , ", ";", " , ", " or ", " | ", " या ", " | ", " ya ", " | ", " அல்லது ", " | ")

func choiceTerm(t string, now time.Time) (q WindowOption, neg, ok bool) {
	count := 0
	for _, w := range strings.Fields(t) {
		switch w {
		case "please", "pls", "delivery", "deliver", "on", "the", "in", "slot", "only", "ko", "sirf", "कृपया", "को", "ही", "स्लॉट", "மட்டும்", "தயவுசெய்து", "ஸ்லாட்", "வேண்டும்":
			continue
		case "not", "except", "exclude", "avoid", "skip", "नहीं", "छोड़कर", "मत", "nahi", "nahin", "வேண்டாம்", "தவிர":
			if neg {
				return q, false, false
			}
			neg = true
			continue
		}
		days, slots := scheduleParts(w, now)
		if len(days)+len(slots) != 1 {
			return q, false, false
		}
		if len(days) == 1 {
			if q.Date != "" {
				return q, false, false
			}
			q.Date = days[0]
		}
		if len(slots) == 1 {
			if q.Slot != "" {
				return q, false, false
			}
			q.Slot = slots[0]
		}
		count++
	}
	return q, neg, count > 0
}

func (s *Session) composeWindows(t string, prior *Decision, old *WindowOptions, now time.Time) (Reply, bool) {
	if prior != nil && prior.Action != "reattempt" {
		return Reply{}, false
	}
	if len(t) > 800 || strings.Contains(t, "|") {
		return Reply{}, false
	}
	t = choiceWords.Replace(t)
	parts := strings.Split(t, ",")
	options := strings.Split(parts[0], "|")
	var items []WindowOption
	until := now.Add(30 * time.Minute).Unix()
	if len(options) > 1 {
		if len(options) > 6 {
			return s.Question(TopicSlot), true
		}
		date := ""
		if prior != nil {
			date = prior.Fields["date"]
		}
		seen := map[WindowOption]bool{}
		for _, part := range options {
			q, neg, ok := choiceTerm(part, now)
			if !ok || neg || q.Slot == "" {
				return Reply{}, false
			}
			if q.Date != "" {
				date = q.Date
			}
			q.Date = date
			if date == "" {
				return s.Question(TopicDay), true
			}
			if !tms.ValidSlot(now, date, q.Slot) || !now.Before(expiry("", date, q.Slot)) {
				return s.Question(TopicSlot), true
			}
			if !seen[q] {
				items = append(items, q)
				seen[q] = true
			}
		}
		if len(items) < 2 {
			return s.Question(TopicSlot), true
		}
		parts = parts[1:]
	} else if old != nil {
		items = old.Items
		until = old.Until
		if len(parts) == 1 {
			switch t {
			case "yes", "ok", "haan", "हाँ", "हां", "ஆம்", "confirm":
				s.Options = old
				return s.choiceQuestion(), true
			default:
				if n := ordinal19(t); n > 0 {
					if n > len(items) {
						s.Options = old
						return s.choiceQuestion(), true
					}
					items = items[n-1 : n]
					parts = nil
				}
			}
		}
	} else {
		return Reply{}, false
	}
	for _, part := range parts {
		q, neg, ok := choiceTerm(part, now)
		if !ok {
			if old != nil && len(options) == 1 {
				return Reply{}, false
			}
			return s.Question(TopicScope), true
		}
		items = narrow(items, q, neg)
	}
	switch len(items) {
	case 0:
		return s.Question(TopicSlot), true
	case 1:
		o := items[0]
		return s.offerWindow("", o.Date, o.Slot, now), true
	default:
		s.Options = &WindowOptions{Items: items, Until: until, Revision: s.Revision}
		return s.choiceQuestion(), true
	}
}

// Only whole selections from the currently displayed list can be bound.
// A number inside a time, an address or a qualified sentence is not an index.
func ordinal19(text string) int {
	switch strings.Trim(strings.ToLower(strings.TrimSpace(text)), " .,!?।") {
	case "1", "first", "first one", "पहला", "pehla", "முதல்", "முதலாவது":
		return 1
	case "2", "second", "second one", "दूसरा", "dusra", "doosra", "இரண்டாவது":
		return 2
	case "3", "third", "third one", "तीसरा", "teesra", "மூன்றாவது":
		return 3
	case "4":
		return 4
	case "5":
		return 5
	case "6":
		return 6
	}
	return 0
}
