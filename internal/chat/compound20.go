package chat

import (
	"regexp"
	"strings"
	"time"
)

// Each production consumes a whole turn. Treat a correction as a pair of
// signed arguments and bind its negative argument to the pending offer.
// Never discard a free-form suffix (it might be a condition or a veto).
const window20 = `((?:(?:today|tomorrow|aaj|kal|आज|कल|நாளை|இன்று) )?(?:morning|afternoon|evening|subah|dopahar|shaam|सुबह|दोपहर|शाम|காலை|மதியம்|பிற்பகல்|மாலை))`
const lead20 = `^(?:(?:hey|हाय|नमस्ते|வணக்கம்|please|bhai|arre|actually|sure|ok|okay|ठीक है|सुनिए|சரி)[,! ]+)?`
const change20 = `(?:(?:i made a mistake|i was wrong)(?: earlier)?|(?:pehle wala |pichla )?(?:time|slot) galat tha|(?:पहले जो बताया था वो|पहले वाला समय) गलत था|முன்பு சொன்ன நேரம் தவறானது)[.।, ]+`
const tail20 = `(?: ko| को)?(?: hi| ही| மட்டுமே)?(?: (?:deliver kar dena|delivery karni hai|डिलीवरी कर दीजिए|डिलीवरी करनी है|டெலிவரி வேண்டும்|டெலிவரி செய்யலாம்))?`

// A named time in a reason for unavailability is a negative argument,
// never an alternative. Both clauses must be accounted for.
const request20 = `(?:(?:i'd like to|i want to|please) (?:schedule|book) (?:it|delivery) for |let's do |i want it (?:to be )?delivered |can (?:we|you) (?:shift|move|change) (?:the delivery|it) to |मैं (?:इसे )?|क्या हम (?:डिलीवरी को|इसे) |kya hum delivery ko |நான் )?`
const requested20 = `(?: instead| को ही ठीक रहेगा| சரி| only| में ही डिलीवर कराना चाह(?:ता|ती) हूँ| को डिलीवरी के लिए तैयार रहूँ(?:गा|गी)| के लिए (?:शिफ्ट कर|बदल) सकते हैं| shift kar sakte hain| நேரத்தில் விநியோகத்துக்கு தயாராக இருப்பேன்| நேரத்தி(?:ல்|ற்கு) விநியோகத்தை மாற்ற முடியுமா| மட்டும் விநியோகிக்க வேண்டும்)?`
const reason20 = `(?:मैं |main )?` + window20 + `(?:'s not good for me| का समय मेरे लिए नहीं है| நேரம் எனக்கு பொருந்தாது| नहीं| के बजाय| நேரத்திற்குப் பதிலாக| நேரத்திற்கு பதிலாக| இல்லை| काम में व्यस्त हूँ| mein kaam mein busy hoon| நான் வேலை செய்கிறேன்)`
const excluded20 = `(?:(?:not (?:in the )?|i'm (?:busy|tied up)(?: with work| at work)? in the )` + window20 + `|` + reason20 + `)`

var shifts20 = []struct {
	re      *regexp.Regexp
	reverse bool
}{
	{regexp.MustCompile(lead20 + request20 + window20 + requested20 + `[,?.। ]+` + excluded20 + `$`), true},
	{regexp.MustCompile(lead20 + window20 + ` (?:doesn't work(?: for me)?|isn't possible|nahi aa paunga|नहीं आ पाऊंगा|नहीं चलेगा|வேண்டாம்)[, .।]+(?:can you |please )?(?:(?:shift|move|change) (?:it )?to )?` + window20 + tail20 + `$`), false},
	{regexp.MustCompile(lead20 + `(?:can (?:we|you) |let's )(?:push|move|change|switch|shift) (?:it|the delivery|the slot) to ` + window20 + ` instead of (?:the )?` + window20 + `(?:[?.! ]+same day(?:,? just later)?)?$`), true},
	{regexp.MustCompile(lead20 + `(?:(?:क्या हम|kya hum) (?:इसे|isse|ise) )?` + window20 + ` (?:की जगह|के बजाय|ki jagah|ke bajay) ` + window20 + `(?: को दे सकते हैं| ko kar sakte hain)(?:[?।. ]+(?:दिन वही रहेगा|din wahi rahega)(?:,? (?:बस समय बदलें|bas time change karo))?)?$`), false},
	{regexp.MustCompile(lead20 + `(?:` + change20 + `)?(?:it needs to be |make it |please )?` + window20 + tail20 + `[, ]+(?:not ` + window20 + `|` + window20 + ` (?:nahi|नहीं|வேண்டாம்))$`), true},
	{regexp.MustCompile(lead20 + change20 + window20 + tail20 + `$`), true},
}
var decline20 = regexp.MustCompile(`^(?:(?:i'm )?sorry,? (?:but )?|मुझे खेद है,? (?:पर )?|mujhe maaf karo,? (?:par )?|மன்னிக்கவும்,? (?:ஆனால் )?)?(?:i (?:won't|cannot|can't) accept (?:the delivery|the parcel|it)|मैं (?:डिलीवरी|पार्सल) स्वीकार नहीं करूँ(?:गा|गी)|main (?:delivery|parcel) accept nahi karun(?:ga|gi)|நான் (?:விநியோகத்தை|பார்சலை) ஏற்க மாட்டேன்)[.।, ]+`)
var sendBack20 = regexp.MustCompile(`^(?:(?:कृपया )?(?:पैकेज|पार्सल) को भेजने वाले को वापस भेजें|(?:kripya |please )?(?:parcel|order) ko sender ko wapas (?:bhejo|bhej do))$`)

var thanks20 = regexp.MustCompile(`[?!.।, ]+(?:thank you|thanks|thx|धन्यवाद|நன்றி)$`)

func refusedShipment20(t string) bool {
	if refusal20.MatchString(t) {
		return true
	}
	i := decline20.FindStringIndex(t)
	return i != nil && (back18.MatchString(t[i[1]:]) || sendBack20.MatchString(t[i[1]:]))
}

var refusal20 = regexp.MustCompile(`^(?:no(?: thanks)?[, ]+i (?:don't|do not) want (?:it|this|the parcel)[., ]+(?:please )?send (?:it|the parcel) back(?: to (?:the )?sender)?|(?:नहीं[, ]+)?मुझे (?:यह |ये )?(?:पार्सल|पैकेज|ऑर्डर) नहीं चाहिए[।., ]+(?:कृपया )?इसे (?:भेजने वाले को |प्रेषक को )?वापस (?:कर दें|भेज दें)|(?:nahi(?: bhai)?[, ]+)?mujhe (?:ye )?(?:parcel|order) nahi chahiye[., ]+(?:please )?(?:ise |isse )?(?:sender ko )?wapas (?:kar do|bhej do)|(?:இல்லை[, ]+)?எனக்கு (?:இந்த )?பார்சல் வேண்டாம்[., ]+(?:தயவுசெய்து )?(?:அனுப்பியவருக்கு |அனுப்புநருக்கு )?திரும்ப அனுப்பவும்)$`)

func bindShift20(t string, p *Decision, now time.Time) string {
	if p == nil || p.Action != "reattempt" || p.Revision == 0 {
		return t
	}
	normalized := strings.NewReplacer("பிற்பகலில் ", "பிற்பகல் ", "காலையில் ", "காலை ", "மாலையில் ", "மாலை ").Replace(t)
	for _, rule := range shifts20 {
		m := rule.re.FindStringSubmatch(normalized)
		if m == nil {
			continue
		}
		old, next := "", m[1]
		if len(m) > 2 {
			old = strings.Join(m[2:], "")
		}
		if !rule.reverse {
			old, next = next, old
		}
		return validateReplacement(t, old, next, p, now)
	}
	return t
}

// Bind both arguments to the outstanding proposal. Never infer a new
// day or silently accept a rejected slot that was not offered.
func validateReplacement(t, old, next string, p *Decision, now time.Time) string {
	days, _ := scheduleParts(t, now)
	_, removed := scheduleParts(old, now)
	_, chosen := scheduleParts(next, now)
	if len(days) > 1 || len(days) == 1 && days[0] != p.Fields["date"] || old != "" && (len(removed) != 1 || removed[0] != p.Fields["slot"]) || len(chosen) != 1 || chosen[0] == p.Fields["slot"] {
		return ""
	}
	return next
}
