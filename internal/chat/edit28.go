package chat

import (
	"regexp"
	"strings"
	"time"

	"relay/internal/tms"
)

// Parse a correction as two signed spans. The date and slot values are
// extracted separately from the role of each clause. A complete parse
// must use every token, including conditions after the second mention.
type editRole uint8

const (
	rejectWindow editRole = 1 << iota
	requestWindow
)

// Bare Tamil வேண்டாம் can also decline the shipment. Leave it to the
// existing verification path unless the clause supplies more context.
const deliveryNoun = "(?: (?:delivery|डिलीवरी|விநியோகம்))?"
const possible = "(?:isn't possible|is not possible|possible nahi hai|संभव नहीं है|சாத்தியமில்லை)"
const ask = "(?:(?:क्या हम|kya hum)(?: इसे| ise| delivery)? )?"
const schedule = "(?:(?:के लिए |ke liye )?(?:शेड्यूल |schedule )?(?:कर सकते हैं|kar sakte hain)|(?:நேரத்திற்கு )?(?:அட்டவணை செய்ய|அனுப்ப) முடியுமா)"

var rejection = regexp.MustCompile("^(?:" +
	"@" + deliveryNoun + " " + possible +
	"|@ (?:நேரத்திற்கு )?inplaceof|@ மிகவும் சீக்கிரம்" +
	"|i(?:'ll| will) be (?:away|out|busy) in the @|(?:मैं|main) @ (?:बाहर रहूँगा|bahar rahunga)" +
	"|(?:i(?: am|'m) (?:not available|not free|busy|away|out|at work|in class)|i (?:can't|cannot|won't be able to) (?:receive|accept|take) (?:the parcel|it|delivery)) (?:in the )?@" +
	"|" + unsuitableEN +
	"|(?:मैं |main |நான் |இதை )?@ (?:ko |को )?(?:नहीं|नहीं चल पाएगा|उपलब्ध नहीं हूँ|नहीं चलेगा|बहुत जल्दी है|बाहर है|मुझे नहीं मिलना|मैं (?:बाहर|व्यस्त) हूँ|nahi|nahin|nahi chalega|available nahi hoon|nahi ho payega|bahut (?:jaldi|early) hai|outside|mujhe nahi milna|main (?:busy|bahar) hoon|நான் வெளியில் இருப்பேன்|எனக்கு வர வேண்டாம்|வர முடியாது|நான் வீட்டில் இல்லை|முடியாது|அல்ல)" +
	"|not (?:in the )?@|@ (?:nahi hai|வேண்டாம் எனக்கு)" +
	")$")
var replacement = regexp.MustCompile("^(?:" +
	ask + "@ (?:में |mein )?" + schedule +
	"|(?:मैं |mujhe |நான் )?@ (?:को पसंद करूंगा|pasand hai|விரும்புகிறேன்|விநியோகம் செய்யவும்)" +
	"|(?:can|could) we (?:move|push|shift) (?:it|the delivery) to @" +
	"|(?:(?:can|could|would) you )?(?:please )?(?:deliver|send|bring|drop off)(?: (?:it|the parcel|the package))? (?:in the )?@(?: instead)?" +
	"|(?:please )?(?:make it|move it to|reschedule for|switch to|shift it to|change it to|i prefer|i can receive it|i am available|i'm available) @(?: instead)?" +
	"|@ (?:works(?: best)?(?: for me)?|is better|is fine|would be better|please|kaam karega|best hai|theek hai|sahi hai|ठीक है|बेहतर है|சரி|நல்லது)" +
	"|(?:please )?(?:इसे |इसे केवल |இதை )?@(?: ko| में| को| ही| மட்டும்| நேரத்தில்)? (?:delivery (?:karo|karein|kar do|kar dena)|deliver (?:karo|karein|kar do|kar dena)|bhej dena|aana|bhej do|kar do|कर दें|कर दीजिए|डिलीवरी (?:करें|कर दो|करना|कर दीजिए)|डिलीवर करें|भेज दें|के लिए शेड्यूल करें|டெலிவரி செய்யவும்|அனுப்பவும்|டெலிவரி வேண்டும்)" +
	")$")
var bareWindow = regexp.MustCompile("^(?:actually |यह वास्तव में |அது உண்மையில் )?@(?: है)?$")
var transition = regexp.MustCompile("^(?:(?:so|but|instead|please|kripya|तो|इसलिए|लेकिन|isliye|toh|lekin|எனவே|ஆனால்|அதனால்) )+")

func signedEdit(old, next string) bool {
	explicit := replacement.MatchString(next) || available40.MatchString(next)
	if !explicit && !bareWindow.MatchString(next) {
		return false
	}
	// Preserve existing shorthand, but a work or household conflict alone
	// cannot turn a bare time mention into a delivery request.
	return rejection.MatchString(old) || unavailable40.MatchString(old) ||
		explicit && conflict41.MatchString(old)
}

// Enumerate every possible clause boundary. Retain a single direction
// only when all complete interpretations agree. Never infer a time from
// a rejection alone. The selected replacement still needs confirmation.
func resolveEdit28(text string, p *Decision, deadline int64, now time.Time) string {
	if p == nil || p.Action != "reattempt" || p.Revision == 0 || deadline <= now.Unix() || len(text) > 650 || strings.ContainsAny(text, "@0123456789") {
		return ""
	}
	t := strings.Join(strings.Fields(contrastTerms.Replace(exclusionForm.Replace(text))), " ")
	spans := editMention.FindAllStringIndex(t, 3)
	if len(spans) != 2 {
		return ""
	}
	a, b := spans[0], spans[1]
	if a[0] > 0 && t[a[0]-1] != ' ' || a[1] >= b[0] || t[a[1]] != ' ' || t[b[0]-1] != ' ' || b[1] < len(t) && t[b[1]] != ' ' {
		return ""
	}
	prefix := editIntro.ReplaceAllString(t[:a[0]], "")
	// In a shared question the subject scopes over both time arguments.
	if strings.HasPrefix(t[a[1]:b[0]], " inplaceof ") && questionSubject.MatchString(prefix) {
		prefix = ""
	}
	suffix := t[b[1]:]
	bridge := t[a[1]:b[0]]
	if len(strings.Fields(bridge)) > 16 {
		return ""
	}
	var accepted, learned editRole
	relation := prefix + "@" + bridge + "@" + suffix
	calendar := calendar42(t)
	if calendar && prefix != t[:a[0]] {
		return ""
	}
	if !calendar && directedEdit.MatchString(relation) {
		accepted = rejectWindow
		if reverseEdit.MatchString(relation) {
			accepted = requestWindow
		}
	}
	for i, ch := range bridge {
		if ch != ' ' {
			continue
		}
		left := prefix + "@" + bridge[:i]
		right := transition.ReplaceAllString(bridge[i+1:]+"@"+suffix, "")
		if calendar {
			if calendarPair42(left, right) {
				learned |= rejectWindow
			}
			continue
		}
		if accepted == 0 {
			learned |= learnedPair42(left, right)
		}
		if signedEdit(right, left) {
			accepted |= requestWindow
		}
		if signedEdit(left, right) {
			accepted |= rejectWindow
		}
	}
	if accepted == 0 {
		accepted = learned
	}
	if accepted != requestWindow && accepted != rejectWindow {
		return ""
	}
	from, to := t[a[0]:a[1]], t[b[0]:b[1]]
	if accepted == requestWindow {
		from, to = to, from
	}
	if validateReplacement(t, from, to, p, now) == "" {
		return ""
	}
	_, slots := scheduleParts(to, now)
	if len(slots) != 1 || !tms.ValidSlot(now, p.Fields["date"], slots[0]) {
		return ""
	}
	return slots[0]
}

var exclusionForm = strings.NewReplacer("ke bajaye", "ke bajay", "காலையிலல்லாமல்", "காலை அல்ல", "மாலையிலல்லாமல்", "மாலை அல்ல", "மதியத்திலல்லாமல்", "மதியம் அல்ல")
var questionSubject = regexp.MustCompile("^" + ask + "$")
var editIntro = regexp.MustCompile(intro)
var editMention = regexp.MustCompile(window20)

// An ablative alone can start a range. Only translate a complete transfer
// command into the existing directed edit after checking the pending window.
var tamilTransfer = regexp.MustCompile(`^(காலையிலிருந்து|மதியத்திலிருந்து|மாலையிலிருந்து) (காலைக்கு|மதியத்திற்கு|மதியத்துக்கு|மாலைக்கு) (?:மாற்றுங்க|மாற்றுங்கள்|மாற்றவும்)[.!]?$`)

func tamilTransferContext(raw string, p *Decision, deadline int64, now time.Time) string {
	if len(raw) > 650 {
		return raw
	}
	m := tamilTransfer.FindStringSubmatch(strings.TrimSpace(raw))
	if m == nil {
		return raw
	}
	from := map[string]string{"காலையிலிருந்து": "காலை", "மதியத்திலிருந்து": "மதியம்", "மாலையிலிருந்து": "மாலை"}[m[1]]
	edit := from + " நேரத்தை " + tamilWindow[m[2]] + " மாற்றவும்"
	if resolveEdit28(edit, p, deadline, now) == "" {
		return raw
	}
	return edit
}
