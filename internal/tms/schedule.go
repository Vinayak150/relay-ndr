package tms

import "time"

// IST has no seasonal offset changes. Use calendar days at the carrier, never the host's date.
var ist = time.FixedZone("IST", 19800)

func ValidSlot(now time.Time, date, slot string) bool {
	if slot != "morning" && slot != "afternoon" && slot != "evening" {
		return false
	}
	day, err := time.ParseInLocation(time.DateOnly, date, ist)
	if err != nil || day.Weekday() == time.Sunday {
		return false
	}
	today := now.In(ist)
	return date >= today.Format(time.DateOnly) && date <= today.AddDate(0, 0, 3).Format(time.DateOnly)
}
