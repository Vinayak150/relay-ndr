package chat

import (
	"math"
	"strings"
	"unicode"
)

// A local character n-gram model. Train from independent synthetic cues,
// never from live messages, the replay ZIP or test labels. A match can
// block a proposal or supply a tentative slot, never grant consent.
type prototype struct {
	label  string
	vector map[string]float64
}
type posting struct {
	row    int
	weight float64
}
type subwordModel struct {
	index map[string][]posting
	rows  []prototype
	idf   map[string]float64
}

func features(text string) map[string]float64 {
	out := map[string]float64{}
	for _, token := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsMark(r) }) {
		chars := []rune("^" + token + "$")
		if len(chars) < 4 || len(chars) > 48 {
			continue
		}
		for n := 2; n <= 4; n++ {
			for i := 0; i+n <= len(chars); i++ {
				out[string(chars[i:i+n])] = 1
			}
		}
	}
	return out
}
func (m subwordModel) normalize(v map[string]float64) {
	var norm float64
	for k := range v {
		w, ok := m.idf[k]
		if !ok {
			w = 1
		}
		v[k] = w
		norm += w * w
	}
	if norm > 0 {
		for k := range v {
			v[k] /= math.Sqrt(norm)
		}
	}
}
func trainCues(data string) subwordModel {
	m := subwordModel{idf: map[string]float64{}}
	for _, line := range strings.Split(strings.TrimSpace(data), "\n") {
		label, samples, ok := strings.Cut(line, " ")
		if !ok {
			panic("invalid cue row")
		}
		for _, sample := range strings.Split(samples, "|") {
			v := features(sample)
			m.rows = append(m.rows, prototype{label, v})
			for k := range v {
				m.idf[k]++
			}
		}
	}
	for k, n := range m.idf {
		m.idf[k] = 1 + math.Log(float64(len(m.rows)+1)/(1+n))
	}
	m.index = make(map[string][]posting, len(m.idf))
	for i, r := range m.rows {
		m.normalize(r.vector)
		for k, w := range r.vector {
			m.index[k] = append(m.index[k], posting{i, w})
		}
		m.rows[i].vector = nil
	}
	return m
}
func (m subwordModel) predict(t string, floor, margin float64) string {
	v := features(t)
	m.normalize(v)
	best := map[string]float64{}
	scores := make([]float64, len(m.rows))
	for k, w := range v {
		for _, p := range m.index[k] {
			scores[p.row] += p.weight * w
		}
	}
	for i, dot := range scores {
		r := m.rows[i]
		if dot > best[r.label] {
			best[r.label] = dot
		}
	}
	for label, score := range best {
		if score < floor {
			continue
		}
		wins := true
		for other, s := range best {
			if other != label && score-s < margin {
				wins = false
			}
		}
		if wins {
			return label
		}
	}
	return ""
}

var intentCues = trainCues(`
hold suspicious payment|fraudulent link|unsafe payment|suspicious url|unauthorised payment|scammed online|payment security|phishing
hold संदिग्ध भुगतान|फर्जी लिंक|पेमेंट सुरक्षित|साइबर ठगी|पेमेंट धोखाधड़ी|गलत लिंक
hold போலியான இணைப்பு|பணம் மோசடி|பாதுகாப்பானதா|சந்தேகமாக உள்ளது|ஏமாற்று வேலை
hold payment completed|transaction successful|money deducted|already transferred|payment unsuccessful|payment receipt|payment failed|transaction pending|payment debited|payment stuck|online payment charges|cancel fee|cancellation charges|changed my mind|keep my parcel|not certain|not decided|not confirmed|not available|unavailable|confused|undecided|postpone decision|hold cancellation|cancel request withdrawn|cancel cancellation|cancel return
hold payment kar chuka|paisa kat gaya|paise bhej diye|pehle hi bhar diya|payment hogaya|kitna lagega|cancel karne ka paisa|abhi decide nahi|soch raha|pata nahi|pakka nahi|wapas nahi|abhi ruk jao
hold भुगतान कर दिया|भुगतान हो चुका|पैसे भेज दिए|पैसा काट लिया|पैसे कट चुके|रद्द करने का खर्च|कितने पैसे लगेंगे|पक्का नहीं|तय नहीं|फैसला बाकी|अभी रुको|रद्द नहीं करना
hold ஏற்கனவே செலுத்திவிட்டேன்|பணம் செலுத்தியாச்சு|பணம் போய்விட்டது|பணம் செலுத்திவிட்டேன்|காசு அனுப்பிட்டேன்|கட்டணம் எவ்வளவு|செலவு எவ்வளவு|ரத்து செய்யாதீர்கள்|இன்னும் முடிவு செய்யவில்லை|உறுதியாக தெரியவில்லை
hold is it cancelled|was my order cancelled|cancellation status|status of cancellation|is cancelled|do i pay extra|what does prepaid mean|payment done|want cash|payment already made|keep paying cash|not finalized|not final|timing doubtful
hold cancel ho gaya|cancel hua hai|cancel ho chuka|cancel ho gya|cancel hua kya|paise kat gaye|cash rakhna|cod hi rakhna|fix nahi hai|abhi tay nahi
hold रद्द हो गया|रद्द हुआ|रद्द किया गया|रद्द है क्या|पैसा कट गया|कैश ही रखना|नकद ही रखना|समय तय नहीं|अभी निश्चित नहीं|भुगतान कर चुका
hold ரத்து செய்யப்பட்டதா|ரத்து ஆகிவிட்டதா|ரத்து ஆனதா|ரத்து ஆச்சா|பணம் கழிக்கப்பட்டது|பணம் எடுக்கப்பட்டது|உறுதி இல்லை|நேரம் சரியில்லை|முடிவு செய்யல
request pay online|switch to prepaid|online payment|want prepaid|cancel parcel|return package|send back|cancel order|want to return|delivery tomorrow|reschedule delivery|online karna hai|wapas bhejo|वापस भेजें|ऑनलाइन भुगतान करना|रद्द करें|ஆன்லைனில் செலுத்த வேண்டும்|ரத்து செய்யவும்|திருப்பி அனுப்புங்கள்
`)

var slotCues = trainCues(`
morning morning|mornin|subah|subha|savere|savera|सुबह|सवेरे|காலை|காலையில்|kaalai
afternoon afternoon|dopahar|dopaher|dopher|dupehar|दोपहर|மதியம்|மதியத்தில்|madhiyam
evening evening|shaam|sham|शाम|संध्या|மாலை|மாலையில்|சாயங்காலம்|maalai
`)

// Keep competing labels separate. No approximate dates or confirmations.
func inferredSlots(t string) []string {
	var out []string
	seen := map[string]bool{}
	for _, w := range strings.Fields(t) {
		if len([]rune(w)) < 5 {
			continue
		}
		if label := slotCues.predict(w, .64, .14); label != "" && !seen[label] {
			out = append(out, label)
			seen[label] = true
		}
	}
	return out
}

// Scan clauses as well as the whole turn so polite filler cannot drown out
// a short veto. This layer can only ask for clarification.
func uncertain(t string) bool {
	clean := background.Replace(t)
	if intentCues.predict(clean, .72, .12) == "hold" {
		return true
	}
	words := strings.Fields(clean)
	if len(words) > 80 {
		return true
	}
	for i := range words {
		for size := 2; size <= 4 && i+size <= len(words); size++ {
			if intentCues.predict(strings.Join(words[i:i+size], " "), .84, .12) == "hold" {
				return true
			}
		}
	}
	return false
}
