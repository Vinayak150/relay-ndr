package chat

import (
	"regexp"
	"strings"
)

var (
	pinReply      = regexp.MustCompile(`(?i)^(?:(?:sorry|माफ़ कीजिए|மன்னிக்கவும்)[, ]+)?(?:(?:it is|pin(?:\s*code)?|पिनकोड|அஞ்சல் குறியீடு)\s*:?\s*)?([1-9][0-9]{5})(?:\s+(?:hai|है))?$`)
	streetWithPin = regexp.MustCompile(`(?i)^(?:full address|address|पता|முகவரி)\s*:\s*([^,]+),\s*([1-9][0-9]{5})$`)
	landmarkReply = regexp.MustCompile(`(?i)^(?:landmark|लैंडमार्क|அடையாளம்)\s*:\s*([^,]+)$`)
)

// Merge only unambiguous replies to a missing field. A new address
// invalidates old components, even when both streets share a PIN.
func addressParts(raw, city string, prior *Decision) map[string]string {
	f := map[string]string{"city": city}
	clean := strings.Trim(strings.TrimSpace(raw), " .।")
	var old map[string]string
	if prior != nil && prior.Action == "address" {
		old = prior.Fields
	}
	if m := pinReply.FindStringSubmatch(clean); m != nil {
		f["pincode"] = m[1]
		if old["line1"] != "" {
			f["line1"] = old["line1"]
			f["landmark"] = old["landmark"]
		}
		return f
	}
	if m := landmarkReply.FindStringSubmatch(clean); m != nil && old["line1"] != "" && old["landmark"] == "" && !digits.MatchString(clean) {
		f["line1"] = old["line1"]
		f["landmark"] = strings.TrimSpace(m[1])
		f["pincode"] = old["pincode"]
		return f
	}
	pins := digits.FindAllString(raw, -1)

	if m := streetWithPin.FindStringSubmatch(clean); m != nil && len(pins) == 1 {
		f["line1"] = strings.TrimSpace(m[1])
		f["pincode"] = m[2]
	} else if m := landmark.FindStringSubmatch(addressStart.ReplaceAllString(strings.TrimSpace(raw), "")); m != nil {
		f["line1"] = strings.TrimSpace(m[1])
		if len(pins) == 1 {
			f["pincode"] = pins[0]
		}
		f["landmark"] = strings.TrimSpace(m[2] + m[3])
		if len(pins) == 0 && old["line1"] == "" && old["landmark"] == "" {
			f["pincode"] = old["pincode"]
		}
	}
	return f
}
