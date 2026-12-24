package chat

import (
	"testing"
	"time"
)

func TestAvailability41(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, pair := range [][2]string{
		{"the morning doesn't work", "could we do afternoon"},
		{"i finish work too late for morning", "afternoon works"},
		{"सुबह घर पे कोई नहीं होगा", "दोपहर में देना"},
		{"subah ko office hai", "dopahar chalega"},
		{"காலை எனக்கு வேலை இருக்கு", "மதியம் தர முடியுமா"},
	} {
		s := Session{Language: "en", Reason: "CUSTOMER_NOT_REACHABLE"}
		s.Turn("tomorrow morning", now, nil)
		old, next := pair[0], pair[1]
		for _, msg := range []string{old + ", " + next, next + ", " + old} {
			if resolveEdit28(msg, s.Pending, s.WindowUntil, now) != "afternoon" {
				t.Errorf("missed %q", msg)
			}
		}
		for _, msg := range []string{old + ", afternoon", old + ", " + next + " if i call", next + ", " + old + " and cancel", old + ", not afternoon"} {
			if resolveEdit28(msg, s.Pending, s.WindowUntil, now) != "" {
				t.Errorf("unsafe %q", msg)
			}
		}
	}
}
