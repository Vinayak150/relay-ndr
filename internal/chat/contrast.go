package chat

import (
	"regexp"
	"strings"
	"time"
)

// A contrast has two operands. Normalize only complete recognized spans.
// Unknown words (including conditions), exact times and extra alternatives
// prevent a match. Order is determined by the relation, not mention order.
var contrastTerms = strings.NewReplacer(
	"காலைக்கு", "காலை", "காலையில்", "காலை", "மதியத்திற்கு", "மதியம்", "மாலைக்கு", "மாலை", "மாலையில்", "மாலை", "பிற்பகலில்", "பிற்பகல்",
	"की जगह", "inplaceof", "की बजाय", "inplaceof", "के बजाय", "inplaceof", "ki jagah", "inplaceof", "ke badle", "inplaceof", "ke bajay", "inplaceof", "பதிலாக", "inplaceof",
	"मुझे माफ़ कीजिए", "sorry", "माफ़ कीजिए", "sorry", "மன்னிக்கவும்", "sorry",
	"कृपया", "please", "தயவுசெய்து", "please", "plz", "please", "pls", "please",
	"’", "'", "।", " ", ",", " ", ".", " ", "!", " ", "?", " ",
)

const intro = "^(?:(?:hey|नमस्ते|வணக்கம்|माफ़ करना|ok|okay|sorry|actually|please|sure|ठीक है|சரி|haan|i misspoke|मैंने गलत कहा|நான் தவறாகக் கூறினேன்) )*"
const destination = "(?:(?:(?:can you|क्या आप|kya aap|நீங்கள்) )?(?:please |actually )?(?:make it |it is actually |यह वास्तव में |அது உண்மையில் |deliver (?:it )?(?:in the )?|(?:move|shift|change|reschedule) (?:it|the delivery|delivery) to |let's do (?:it )?|इसे |இதை )?)"
const ending = "(?: (?:ko|को|में|mein|க்கு|நேரத்தில்))?(?: (?:अच्छा है|ठीक है|சரி|works(?: best for me)?|बेहतर है|best hai|சிறந்தது|is fine|कर दें|कर दो|कर देते हैं|kar do|kar dete hain|kar dena|bhej do|செய்யலாம்|அனுப்பவும்|के लिए बदल दीजिए|ke liye change kar do|delivery kar do|डिलीवर करें|டெலிவரி செய்யவும்|deliver karein|(?:delivery|deliver) kar sakte (?:ho|hain)|डिलीवर कर सकते हैं|डिलीवरी कर सकते हैं|டெலிவரி செய்ய முடியுமா|instead))?"
const finish = "(?: (?:please|thanks|thank you|ठीक है|சரி|धन्यवाद|நன்றி))*$"
const negative = "(?:nahi|nahin|नहीं|வேண்டாம்|அல்ல|இல்லை|doesn't work|is too early(?: for me)?|is out|is bad for work|bahut jaldi hai|மிகவும் முன்கூட்டியே உள்ளது|நீக்கப்பட்டுள்ளது|बहुत जल्दी है|bahut early hai|மிகவும் முன்)"

// Availability and the requested replacement must each resolve independently.
const unavailable = "(?:मैं |main |நான் )" + window20 + " (?:उपलब्ध नहीं हूँ|available nahi hoon|கிடைக்கவில்லை) "

// An open question about the possibility of a change, without a direct
// delivery request, is deliberately outside the grammar.
var contrasts = []struct {
	re       *regexp.Regexp
	newFirst bool
}{
	{regexp.MustCompile(intro + unavailable + destination + window20 + ending + finish), false},
	{regexp.MustCompile(intro + destination + window20 + ending + " instead of (?:the )?" + window20 + finish), true},
	{regexp.MustCompile(intro + "(?:क्या )?" + window20 + " inplaceof " + destination + window20 + ending + finish), false},
	{regexp.MustCompile(intro + "instead of " + window20 + " " + destination + window20 + ending + finish), false},
	{regexp.MustCompile(intro + destination + window20 + "(?: works| works best for me| is fine| ठीक है| बेहतर है| best hai| சரி| சிறந்தது)? (?:not (?:in the )?" + window20 + "|" + window20 + " " + negative + ")" + finish), true},
	{regexp.MustCompile(intro + window20 + " " + negative + " " + destination + window20 + ending + finish), false},
	{regexp.MustCompile(intro + "not (?:in the )?" + window20 + " " + destination + window20 + ending + finish), false},
	{regexp.MustCompile(intro + window20 + " (?:मैं (?:ट्रेन में|व्यस्त|बाहर) हूँ इसलिए|main (?:train mein|busy|bahar) hoon isliye|நான் (?:ரயிலில்|வெளியே) இருப்பேன் எனவே) " + destination + window20 + ending + finish), false},
	{regexp.MustCompile(intro + "i(?: am|'m) (?:travelling|away|not free|at work|in class|busy|on a train) " + window20 + " (?:so )?" + destination + window20 + ending + finish), false},
	{regexp.MustCompile(intro + destination + window20 + ending + finish), true},
}

func contrastWindow(text string, p *Decision, now time.Time) string {
	if strings.Contains(text, "inplaceof") || p == nil || p.Action != "reattempt" || p.Revision == 0 || len(text) > 600 {
		return text
	}
	t := strings.Join(strings.Fields(contrastTerms.Replace(text)), " ")
	for _, rule := range contrasts {
		parts := rule.re.FindStringSubmatch(t)
		if parts == nil {
			continue
		}
		from, to := "", parts[1]
		if len(parts) > 2 {
			from = strings.Join(parts[2:], "")
		}
		if !rule.newFirst {
			from, to = to, from
		}
		return validateReplacement(t, from, to, p, now)
	}
	return text
}

// A long message mentioning only the existing time is not an edit.
// Require a delivery or availability cue before reusing a pending date.
func repeatsWithoutContext(text string, p *Decision, now time.Time) bool {
	if p == nil || p.Action != "reattempt" || p.Revision == 0 || len(strings.Fields(text)) < 7 {
		return false
	}
	_, slots := scheduleParts(text, now)
	if len(slots) != 1 || slots[0] != p.Fields["slot"] {
		return false
	}
	return !has(text, "deliver", "shipment", "package", "parcel", "slot", "available", "works", "schedule", "receive", "डिलीवर", "पार्सल", "समय", "उपलब्ध", "भेज", "डिलीवरी", "स्लॉट", "பார்சல்", "டெலிவரி", "அனுப்ப", "விநியோக", "நேரம்", "bhej", "aana", "aa jana")
}
