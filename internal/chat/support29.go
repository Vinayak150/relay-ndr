package chat

import (
	_ "embed"
	"strings"
	"time"
	"unicode"
)

//go:embed support29.txt
var vocabulary29 string
var residual29 = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(vocabulary29) {
		m[w] = true
	}
	return m
}()

// A time can swamp the domain score. Re-evaluate the words explaining it.
// Only veto a new offer. This path cannot choose a slot or authorize writes.
func unsupportedSchedule(raw string, prior *Decision, now time.Time) bool {
	if len(raw) > 2400 {
		return true
	}
	t := strings.ToLower(raw)
	if deliveryVerb.MatchString(t) || word(t, "order", "parcel", "package", "courier", "slot", "shipment", "डिलिवरी", "पार्सल", "பார்சல்") {
		return false
	}
	// Do not reuse a previously offered time to complete an unrelated
	// date-only sentence. Short answers can fill a missing field.
	if prior != nil && prior.Action == "reattempt" && prior.Revision > 0 {
		days, windows := scheduleParts(t, now)
		if len(days) == 1 && len(windows) == 0 && len(strings.Fields(t)) > 1 && !has(t, "same time", "same slot", "same window", "instead", "please", "rather", "change", "shift", "move", "actually", "वही", "அதே", "wahi", "usi time", "same day", "day after tomorrow", "நாளை மறுநாள்") {
			return true
		}
	}
	if word(t, "temperature", "degrees", "degree", "precipitation", "forecast", "alert", "alerts", "remind", "event", "events") || has(t, "send a message", "to message", "text my") {
		return true
	}
	for _, w := range strings.FieldsFunc(t, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsMark(r) }) {
		if residual29[w] {
			return true
		}
	}
	return false
}
