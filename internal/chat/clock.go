package chat

import (
	"regexp"
	"strconv"
	"strings"
)

// Interpret clock notation independently of the UI language. Resolve only
// explicit 24-hour clocks or AM/PM. A bare hour remains ambiguous.
var clockToken = regexp.MustCompile(`\b([0-9]{1,2})(?::([0-9]{2})\s*([ap]\.?m)?|\s*([ap]\.?m))\b`)
var bareHour = regexp.MustCompile(`\b[0-9]{1,2}\s*(?:बजे|மணி|baje|o'clock)`)
var rangeClock = regexp.MustCompile(`\b[0-9]{1,2}(?::[0-9]{2})?\s*[-–]\s*[0-9]{1,2}(?::[0-9]{2}|\s*[ap]\.?m)\b`)

func latinDigits(t string) string {
	return strings.Map(func(r rune) rune {
		for _, base := range []rune{'०', '௦', '０'} {
			if r >= base && r <= base+9 {
				return '0' + r - base
			}
		}
		return r
	}, t)
}

// "?" means conflict or insufficient precision. Never map it to a slot.
func clockSlot(t string, named []string) string {
	t = latinDigits(t)
	clocks := clockToken.FindAllStringSubmatch(t, -1)
	if len(clocks) == 0 {
		if len(named) == 0 && bareHour.MatchString(t) {
			return "?"
		}
		return ""
	}
	if rangeClock.MatchString(t) || len(clocks) != 1 || len(named) == 0 && has(t, "before ", "after ", "between ", "earlier than ", "later than ", "से पहले", "के बाद", "முன்", "பிறகு", "se pehle", "ke baad") {
		return "?"
	}
	c := clocks[0]
	h, _ := strconv.Atoi(c[1])
	min, _ := strconv.Atoi(c[2])
	suffix := c[3] + c[4]
	if min > 59 {
		return "?"
	}
	if suffix != "" {
		if h < 1 || h > 12 {
			return "?"
		}
		h %= 12
		if suffix[0] == 'p' {
			h += 12
		}
	} else if h < 12 && len(c[1]) == 1 {
		// A short clock such as 7:30 needs a matching daypart.
		if len(named) != 1 {
			return "?"
		}
		if named[0] != "morning" {
			h += 12
		}
	}
	switch {
	case h >= 8 && h < 12:
		return "morning"
	case h >= 12 && h < 17:
		return "afternoon"
	case h >= 17 && h < 21:
		return "evening"
	}
	return "?"
}
