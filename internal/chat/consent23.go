package chat

import (
	"regexp"
	"strings"
)

// A complete, unqualified channel refusal overrides a pending edit.
// Anchor both ends so a time restriction, a quote or an alternative
// channel cannot silently turn a temporary preference into a full STOP.
const contactNoun = `(?:(?:whatsapp |sms )?(?:messages?|texts?|calls?|emails?|notifications?|updates?)|sms|contact)`
const contactVerb = `(?:call|text|message|contact|email|phone)`

var channelRefusal = regexp.MustCompile(`^(?:please )?(?:no (?:more |further )?` + contactNoun + `(?:(?:,? (?:or|and) |, )` + contactNoun + `)*|(?:do not|don't|never) ` + contactVerb + `(?: me)?(?: (?:or|and) ` + contactVerb + `(?: me)?)?)(?: ever again| again| anymore)?(?:,? please)?$`)

func explicitWithdrawal(t string) bool {
	if channelRefusal.MatchString(t) {
		return true
	}
	// Treat a standalone command as its own sentence even when the next
	// sentence expresses uncertainty about the shipment.
	head, _, found := strings.Cut(t, " ")
	if !found {
		return false
	}
	switch head {
	case "stop.", "stop!", "stop,", "stop;", "stop।", "stop:":
		return true
	case "stop":
		return strings.HasPrefix(t, "stop please ") || strings.HasPrefix(t, "stop — ") || strings.HasPrefix(t, "stop – ")
	}
	return false
}
