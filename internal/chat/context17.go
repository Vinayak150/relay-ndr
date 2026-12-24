package chat

import (
	_ "embed"
	"encoding/json"
	"math"
	"regexp"
	"relay/internal/tms"
	"strings"
	"time"
	"unicode"
)

//go:embed context17.json
var contextData []byte

type latent [96]float64
type stateSpace struct {
	Vectors []latent
	Centers map[string]latent
}

var encoder struct {
	Examples []string
	States   map[string]stateSpace
}
var supports []map[string]bool

func init() {
	if err := json.Unmarshal(contextData, &encoder); err != nil {
		panic(err)
	}
	for _, s := range encoder.Examples {
		supports = append(supports, features17(s))
	}
	for _, space := range encoder.States {
		if len(space.Vectors) != len(supports) {
			panic("invalid contextual embedding bank")
		}
	}
	contextData = nil
}
func features17(t string) map[string]bool {
	t = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsNumber(r) {
			return unicode.ToLower(r)
		}
		return ' '
	}, t)
	a := []rune(" " + strings.Join(strings.Fields(t), " ") + " ")
	m := map[string]bool{}
	for n := 2; n <= 4; n++ {
		for i := 0; i+n <= len(a); i++ {
			m[string(a[i:i+n])] = true
		}
	}
	return m
}

// Kernel interpolation of synthetic contextual vectors. Similarity and
// separation are abstention heuristics, never probabilities of consent.
func contextual17(state, t string) string {
	space, ok := encoder.States[state]
	if !ok || len(t) > 600 {
		return ""
	}
	f := features17(t)
	if len(f) < 4 {
		return ""
	}
	var x latent
	peak := 0.
	for i, g := range supports {
		hits := 0
		for k := range g {
			if f[k] {
				hits++
			}
		}
		sim := float64(hits) / math.Sqrt(float64(len(g)*len(f)))
		if sim < .18 {
			continue
		}
		peak = max(peak, sim)
		w := math.Pow(sim, 6)
		for j, v := range space.Vectors[i] {
			x[j] += w * v
		}
	}
	if peak < .34 {
		return ""
	}
	norm := 0.
	for _, v := range x {
		norm += v * v
	}
	if norm == 0 {
		return ""
	}
	best, second, label := -2., -2., ""
	for k, c := range space.Centers {
		score := 0.
		for j, v := range c {
			score += x[j] * v
		}
		score /= math.Sqrt(norm)
		if score > best {
			second, best, label = best, score, k
		} else if score > second {
			second = score
		}
	}
	if best < .25 || best-second < .09 {
		return ""
	}
	return label
}

var oneStep = regexp.MustCompile(`^(?:(?:please|kindly|can you|could you|कृपया|தயவுசெய்து|kripya) )?(?:(?:move|shift|push|make|give|change|book|reschedule)(?: it| this| that| delivery| me)? (?:to )?)?(?:the )?(one (?:time |delivery )?(?:slot|window) (?:later|earlier|forward)|(?:next|previous) (?:delivery |time )?(?:slot|window)|(?:ek|एक) (?:time )?(?:slot|स्लॉट) (?:aage|age|pehle|pahle|आगे|पहले)|(?:agla|pichla|अगला|पिछला) (?:slot|स्लॉट)|(?:அடுத்த|முந்தைய) (?:நேரம்|ஸ்லாட்))(?: (?:please|pls|kar do|karo|कर दो|करें|வேண்டும்))?$`)
var nextDate = regexp.MustCompile(`^(?:please |कृपया |தயவுசெய்து )?(?:same (?:slot|time)[, ]+|उसी समय |அதே நேரத்தில் )?(?:the |move it |shift it )?(?:day after that|one day later|next day|ek din baad|agle din|उसके अगले दिन|एक दिन बाद|அதற்கு அடுத்த நாள்|ஒரு நாள் கழித்து)(?:[, ]+(?:at the same time|same (?:time|slot)|उसी समय|அதே நேரத்தில்|please))?$`)

func (s *Session) relative17(t string, p *Decision, deadline int64, now time.Time) (Reply, bool) {
	t = normalRelative18(relativeUnits18.Replace(t))
	m := oneStep.FindStringSubmatch(t)
	day := nextDate.MatchString(t)
	op := ""
	if !day && m == nil {
		// Named windows belong to the contrast parser ("replace the
		// previous slot with tomorrow afternoon"), not relative arithmetic.
		if _, slots := scheduleParts(t, now); len(slots) > 0 {
			return Reply{}, false
		}
		op = resolve17(t)
		switch op {
		case "":
			return Reply{}, false
		case "ambiguous":
			return s.Question(TopicScope), true
		case "day":
			day = true
		}
	}
	if p == nil || p.Action != "reattempt" || p.Revision <= 0 || s.Revision != p.Revision || deadline > 0 && now.Unix() >= deadline {
		return s.Question(TopicScope), true
	}
	date, slot := p.Fields["date"], p.Fields["slot"]
	if !tms.ValidSlot(now, date, slot) {
		return s.Question(TopicDay), true
	}
	if day {
		d, _ := time.ParseInLocation(time.DateOnly, date, ist)
		date = d.AddDate(0, 0, 1).Format(time.DateOnly)
	} else {
		forward := map[string]string{"morning": "afternoon", "afternoon": "evening"}
		if op == "prev" || m != nil && has(m[1], "earlier", "previous", "pehle", "pahle", "पहले", "पिछला", "pichla", "முந்தைய") {
			forward = map[string]string{"evening": "afternoon", "afternoon": "morning"}
		}
		slot = forward[slot]
	}
	if !tms.ValidSlot(now, date, slot) {
		return s.Question(TopicSlot), true
	}
	return s.offerWindow(t, date, slot, now), true
}

// A negative fragment may refer to the old slot. Require evidence of
// unresolved consent before overriding a grounded correction.
func unresolved17(raw string) bool {
	return has(strings.ToLower(raw), "not sure", "wait until", "wait till", "let me check", "maybe", "not decided", "pehle pooch", "pata nahi", "abhi mat", "तय नहीं", "पक्का नहीं", "पूछकर", "இன்னும் முடிவு", "கேட்டுவிட்டு", "தெரியவில்லை")
}

// Extract exactly one relative operator. Unconsumed clauses make a
// correction ambiguous, even if the embedding confidently matches a slot.
var direction17 = regexp.MustCompile(`(?:come|arrive|deliver) one (?:time )?(?:slot|window) (?:later|earlier)|ek slot (?:pehle|aage) aa|एक स्लॉट (?:पहले|आगे) आ|ஒரு நேரம் (?:முன்பு|பின்னே)|(?:shift|move) it one day later|एक दिन बाद|ek din baad|ஒரு நாள் (?:தள்ளி|கழித்து)|(?:next|previous) (?:delivery |time )?(?:window|slot)|(?:agla|pichhla|pichhle|pichla) (?:time )?slot|(?:अगला|अगले|पिछला|पिछले) (?:समय )?स्लॉट|(?:அடுத்த|முந்தைய) (?:நேர இடைவெளிக்கு|நேரம்|ஸ்லாட்)|next day|अगले दिन|agle din|அடுத்த நாள்`)
var neutral17 = func() map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.Fields("please kindly could can would come deliver arrive try drop bring aa ho isse de इसे दे இதை வைக்க வர கொண்டு வாருங்கள் we you move shift change choose select book reschedule it delivery parcel the to on of for this my that at while keeping keep time window same day instead slot pls me give in kya hum aap usi din ke ko liye kar sakte hain kripya karo do dein mein ise wahi samay seema rakhte hue chahiye karna hai bhejo क्या हम आप कृपया उसी दिन के की को लिए में इसे डिलीवरी चुन सकते हैं शिफ्ट करें कर दो दीजिए स्थानांतरित वही समय सीमा रखते हुए அதே நாளில் நாளின் மாற்ற முடியுமா நேர சாளரத்தை வைத்துக்கொண்டு விநியோகத்தை மாற்றலாமா மாற்றவும் வேண்டும் தயவுசெய்து") {
		out[w] = true
	}
	return out
}()

func resolve17(t string) string {
	// Preserve negative language, conditions and numbers in the residue.
	t = strings.ReplaceAll(t, ",", " ")
	t = strings.Join(strings.Fields(t), " ")
	matches := direction17.FindAllStringIndex(t, -1)
	if len(matches) == 0 {
		return ""
	}
	if len(matches) != 1 {
		return "ambiguous"
	}
	i, j := matches[0][0], matches[0][1]
	if i > 0 && t[i-1] != ' ' || j < len(t) && t[j] != ' ' {
		return "ambiguous"
	}
	op := t[i:j]
	residue := strings.TrimSpace(t[:i] + " " + t[j:])
	day := has(op, "one day later", "एक दिन बाद", "ek din baad", "ஒரு நாள்", "next day", "अगले दिन", "agle din", "அடுத்த நாள்")
	if day && has(residue, "same day", "usi din", "उसी दिन", "அதே நாள்") {
		return "ambiguous"
	}
	if !day && has(residue, "same time", "same slot", "वही समय", "அதே நேர") {
		return "ambiguous"
	}
	for _, v := range strings.Fields(residue) {
		if !neutral17[v] {
			return "ambiguous"
		}
	}
	if day {
		return "day"
	}
	if has(op, "earlier", "pehle", "पहले", "முன்பு", "previous", "pich", "पिछ", "முந்தைய") {
		return "prev"
	}
	return "next"
}

var mute17 = regexp.MustCompile(`^(?:(?:कृपया )?(?:मुझे )?(?:आगे |अब )?(?:कोई )?(?:डिलीवरी )?(?:सूचना|मैसेज|संदेश|अपडेट) (?:न भेजें|मत भेजो)|(?:kripya |please )?(?:mujhe )?(?:aage |ab )?(?:koi )?(?:delivery )?(?:notification|notifications|message|messages|update|updates) (?:na bhejen|na bhejo|mat bhejo))$`)

// Require an explicit refusal followed by an unqualified return instruction.
var refusal17 = regexp.MustCompile(`(?:i (?:won't|will not|cannot) (?:be accepting|accept) (?:this|the|my) (?:package|order|parcel)|मैं इस (?:पार्सल|ऑर्डर) को स्वीकार नहीं करूँगा|main is (?:parcel|order) ko accept nahi karunga|நான் இந்த (?:தொகுப்பை|பார்சலை) ஏற்கமாட்டேன்)$`)
var sendBack17 = regexp.MustCompile(`^(?:(?:please |kindly )?return (?:it|this|the parcel) to (?:the )?sender|(?:कृपया )?इसे प्रेषक को वापस भेजें|(?:kripya |please )?ise sender ko wapas bhejo|(?:தயவுசெய்து )?அதை அனுப்புநருக்கு திருப்பி அனுப்பவும்)$`)

var refusalPrefix = regexp.MustCompile(`^(?:no(?: thanks| thank you)?|nahi|nahin|नहीं|இல்லை)[, ]+`)
var refusalCommand = regexp.MustCompile(`^(?:कृपया )?(?:इसे )?(?:भेजने वाले|प्रेषक) को (?:लौटा दें|वापस भेजें)$|^(?:அனுப்பியவருக்கு|அனுப்புநருக்கு) (?:திரும்ப|திருப்பி) (?:அனுப்பவும்|அனுப்புங்கள்)$|^(?:please )?sender ko (?:wapas|vaapas) bhejo$`)

func rejectAndReturn(t string) bool {
	if m := refusalPrefix.FindStringIndex(t); m != nil {
		tail := t[m[1]:]
		return sendBack17.MatchString(tail) || refusalCommand.MatchString(tail)
	}
	clauses := strings.FieldsFunc(t, func(r rune) bool { return r == '.' || r == '।' })
	if len(clauses) != 2 || !sendBack17.MatchString(strings.TrimSpace(clauses[1])) {
		return false
	}
	left := strings.TrimSpace(clauses[0])
	pos := refusal17.FindStringIndex(left)
	if pos == nil {
		return false
	}
	switch strings.TrimSpace(left[:pos[0]]) {
	case "", "i'm sorry, but", "sorry,", "मुझे खेद है, लेकिन", "mujhe maaf karo, lekin", "எனக்கு வருந்துகிறேன், ஆனால்":
		return true
	}
	return false
}

func hasNamedWindow17(t string, now time.Time) bool {
	_, slots := scheduleParts(t, now)
	return len(slots) != 0
}
