package chat

import (
	"regexp"
	"strings"
	"time"
)

// Restrict suppression to unambiguous future communications. Blocking a
// parcel, deleting old messages and hypothetical questions are different.
var stopFuture18 = regexp.MustCompile(`^(?:(?:please |kindly )?(?:permanently )?(?:block|disable|silence|turn off) (?:all |these |any )?(?:future |further )?(?:delivery |courier |shipment )?(?:texts|messages|notifications|updates)(?: permanently| please)?|(?:कृपया )?(?:भविष्य की|भविष्य के|आगे के) (?:सभी )?(?:डिलीवरी )?(?:संदेश|संदेशों|सूचनाएं|अपडेट)(?: को)? (?:हटाएं|हटाएँ|बंद करें|रोक दें)|(?:தயவுசெய்து )?(?:இனி |எதிர்கால )?(?:டெலிவரி |விநியோக )?(?:செய்திகளை|அறிவிப்புகளை) (?:நிரந்தரமாக )?(?:தடுக்கவும்|நிறுத்தவும்))$`)

// Resolve a single signed unit, independent of politeness and script.
// A relative day preserves the pending slot. A relative window never
// crosses midnight. Unknown units and unparsed clauses cannot bind.
var units18 = regexp.MustCompile(`(?:one|ek|एक|ஒரு) (slot|window|स्लॉट|विंडो|ஸ்லாட்|விண்டோ|day|din|दिन|நாள்) (earlier|pehle|pahle|पहले|முன்பே|முன்பு|later|late|aage|baad|आगे|बाद|பின்னேற்று|பின்னேறலாமா|பின்னேற்றம்|தள்ளிப்|தள்ளி)`)
var wrappers18 = func() map[string]bool {
	out := map[string]bool{}
	for _, v := range strings.Fields("can could you we please kindly move shift it the my me by delivery to slot window time reschedule push change for come deliver bring keep same at on that instead karo kar do ho sakte sakti hai hain kya ko rakho pe kripya pls bhej देना करें कीजिए कृपया क्या समय खिड़की को हो सकता सकती है रखो कर दो इसे डिलीवरी रखें बदलें கால அளவை தயவுசெய்து செய்யவும் செய்யுங்கள் போட முடியுமா மாற்ற மாற்றவும் வேண்டும்") {
		out[v] = true
	}
	return out
}()

func normalRelative18(t string) string {
	key := strings.Trim(strings.ToLower(t), " .,!?।")
	matches := units18.FindAllStringSubmatchIndex(key, -1)
	if len(matches) != 1 {
		return t
	}
	m := matches[0]
	if m[0] > 0 && key[m[0]-1] != ' ' || m[1] < len(key) && key[m[1]] != ' ' {
		return t
	}
	unit, dir := key[m[2]:m[3]], key[m[4]:m[5]]
	rest := key[:m[0]] + " " + key[m[1]:]
	for _, w := range strings.Fields(strings.ReplaceAll(rest, ",", " ")) {
		if !wrappers18[w] {
			return t
		}
	}
	earlier := word(dir, "earlier", "pehle", "pahle", "पहले", "முன்பே", "முன்பு")
	if word(unit, "day", "din", "दिन", "நாள்") {
		if earlier {
			return t
		}
		return "one day later"
	}
	if has(rest, "same slot", "same time", "same window") {
		return t
	}
	if earlier {
		return "one slot earlier"
	}
	return "one slot later"
}

// A polite negative alone is not a parcel refusal. Require both a
// refusal and a return command, with no trailing qualification.
var refuses18 = regexp.MustCompile(`^(?:(?:sorry|माफ़ करें|மன்னிக்கவும்)[, ]+)?(?:i'm not picking (?:this|it) up|no(?: thanks| thank you)?|(?:i )?(?:can't|cannot|won't) (?:accept|take) (?:it|this|the parcel)|मैं (?:इसे )?स्वीकार नहीं कर (?:सकता|सकती)|मैं (?:इसे )?नहीं (?:ले रहा(?:/रही)?|ले रही|लूँगा|लूँगी)(?: हूँ)?|நான் (?:இதை |இதைப் )?(?:பெறவில்லை|வாங்க மாட்டேன்|ஏற்க முடியாது)|நான் (?:இதை )?(?:ஏற்கவில்லை|வாங்கவில்லை|ஏற்கமாட்டேன்))[,।. ]+`)
var back18 = regexp.MustCompile(`^(?:(?:please )?(?:return (?:(?:it|the parcel|the package) )?to (?:the )?sender|send (?:it|this|the parcel) back(?: to (?:the )?sender)?)(?:,? please)?|(?:कृपया )?(?:इसे|पार्सल को|पैकेज को) (?:प्रेषक को |भेजने वाले को )?वापस (?:कर दें|भेज दीजिए|भेज दें|भेजें)|(?:தயவுசெய்து )?(?:(?:அதை|பார்சலை) )?(?:அனுப்புநருக்கு |அனுப்புபவருக்கு )?(?:திருப்பி|திரும்ப) அனுப்பவும்)$`)

func explicitReturn18(t string) bool {
	prefix := refuses18.FindStringIndex(t)
	return prefix != nil && back18.MatchString(t[prefix[1]:])
}

// A day plus an unresolved relative time is not permission to copy the
// old slot to another date. A request to change to the already offered
// date without naming a new slot also needs clarification.
func ambiguousEdit18(t string, p *Decision, now time.Time) bool {
	if p == nil || p.Action != "reattempt" || p.Revision <= 0 {
		return false
	}
	// Explicit preservation of the window is not implicit carry-over.
	if has(t, "same time", "same window", "same slot", "उसी समय", "அதே நேரத்தில்") && resolve17(t) == "day" {
		return false
	}
	days, slots := scheduleParts(t, now)
	if len(days) != 1 || len(slots) != 0 {
		return false
	}
	timeNoun := word(t, "slot", "window", "time", "स्लॉट", "समय") || has(t, "ஸ்லாட்", "சாளர", "நேரம்")
	if !timeNoun {
		return false
	}
	if has(t, "earlier", "later", "previous", "next slot", "pehle", "pahle", "agla", "पहले", "अगले", "बाद में", "முன்பகல்", "பின்னர்", "அடுத்த", "முந்தைய") {
		return true
	}
	change := word(t, "shift", "move", "change", "reschedule", "badal", "बदल", "बदलें", "बदलो") || has(t, "மாற்ற")
	return change && p.Fields["date"] == days[0]
}
