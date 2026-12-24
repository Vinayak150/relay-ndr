package chat

import (
	"fmt"
	"strings"
	"unicode"
)

// Reply language and shipment intent are independent. A standalone language
// request can restate an offer but cannot approve or extend it.
func requestedLanguage(t string) string {
	t = strings.Trim(t, " .,!?।")
	t = strings.TrimPrefix(t, "please ")
	t = strings.TrimSuffix(t, " please")
	for _, prefix := range []string{"reply in ", "respond in ", "speak in ", "switch to ", "continue in ", "use ", "in "} {
		if rest, ok := strings.CutPrefix(t, prefix); ok {
			t = rest
			break
		}
	}
	switch t {
	case "english", "अंग्रेजी में", "अंग्रेज़ी में", "ஆங்கிலத்தில்":
		return "en"
	case "hindi", "hindi mein", "hindi me", "हिंदी", "हिन्दी", "हिंदी में", "हिन्दी में", "हिंदी में बताइए":
		return "hi"
	case "tamil", "தமிழ்", "தமிழில்", "தமிழில் சொல்லுங்கள்":
		return "ta"
	case "hinglish", "hinglish mein", "roman hindi":
		return "hinglish"
	}
	return ""
}
func (s *Session) detect(t string) {
	// Count letters only. A native numeral or punctuation is not language evidence.
	hi, ta := 0, 0
	for _, r := range t {
		if !unicode.IsLetter(r) {
			continue
		}
		if unicode.Is(unicode.Devanagari, r) {
			hi++
		}
		if unicode.Is(unicode.Tamil, r) {
			ta++
		}
	}
	if hi+ta > 0 {
		if hi > ta {
			s.Language = "hi"
		} else if ta > hi {
			s.Language = "ta"
		}
		return
	}
	// Short English politeness, slot names, digits and shared confirmations
	// occur in every language. Require independent evidence to switch.
	if word(t, "naalai", "naalaiku", "naalaikku", "naliku", "naaliku", "kaalai", "maalai", "madhiyam", "anupunga", "anuppunga", "venam", "vendam", "pannunga", "inniku") {
		s.Language = "ta"
		return
	}
	if word(t, "haan", "kya", "kripya", "kal", "parso", "chahiye", "nahi", "nhi", "galat", "hai", "karo", "bhej", "bhejo", "bhejna", "subah", "shaam", "dopahar", "mujhe", "karna", "kardo", "dijiye", "mat", "wapas", "bhi", "abhi", "ke", "kar", "bhejiye") {
		s.Language = "hinglish"
		return
	}
	if word(t, "would", "want", "could", "can", "need", "prefer", "send", "deliver", "instead", "reschedule", "cancel", "switch", "don't") &&
		word(t, "my", "you", "it", "the", "me", "to", "for", "this", "i", "we", "parcel", "order", "delivery") {
		s.Language = "en"
	}
	if s.Language == "" {
		s.Language = "en"
	}
}
func (s *Session) choose(a, b, c, d string) string {
	switch s.Language {
	case "hi":
		return c
	case "ta":
		return d
	case "hinglish":
		return b
	}
	return a
}
func (s *Session) say(k string) Reply {
	v := words[k]
	return Reply{Kind: k, Text: s.choose(v[0], v[1], v[2], v[3])}
}
func (s *Session) confirmation() Reply {
	p := s.Pending
	f := p.Fields
	r := s.say(p.Action)
	switch p.Action {
	case "reattempt":
		r.Text = s.scopeNote() + fmt.Sprintf(r.Text, f["date"], s.say(f["slot"]).Text)
	case "address":
		r.Text = fmt.Sprintf(s.say("confirm_address").Text, strings.Join([]string{f["line1"], f["landmark"], f["city"], f["pincode"]}, ", "))
	}
	r.Kind = "confirm"
	return r
}

var words = map[string][4]string{
	"missed":          {"We missed you. When can we try delivery again?", "Delivery miss ho gayi. Kab dobara aayein?", "डिलीवरी नहीं हो पाई। दोबारा कब आएँ?", "டெலிவரி செய்ய முடியவில்லை. மீண்டும் எப்போது வரலாம்?"},
	"refused":         {"Do you still want the parcel or should we return it?", "Parcel chahiye ya wapas bhejein?", "पार्सल चाहिए या वापस भेजें?", "பார்சல் வேண்டுமா அல்லது திருப்பி அனுப்பலாமா?"},
	"cash":            {"Would you like a prepaid link or another delivery slot?", "Online pay karna hai ya doosra slot chahiye?", "ऑनलाइन भुगतान करना है या दूसरा समय चाहिए?", "ஆன்லைனில் பணம் செலுத்த வேண்டுமா அல்லது வேறு நேரம் வேண்டுமா?"},
	"slot":            {"Choose today or the next three days, except Sunday. Morning, afternoon or evening?", "Aaj se agle 3 din tak Sunday chhodkar din aur time batayein: subah, dopahar ya shaam.", "आज से अगले तीन दिनों में रविवार छोड़कर दिन और समय बताएँ। सुबह, दोपहर या शाम?", "இன்று முதல் அடுத்த மூன்று நாட்களில் ஞாயிறு தவிர நாள் மற்றும் நேரம் சொல்லுங்கள். காலை, மதியம் அல்லது மாலை?"},
	"address":         {"Please send your house number, street, landmark and PIN.", "House number, area, landmark aur PIN bhejiye.", "घर नंबर, गली, पास की पहचान और पिनकोड भेजें।", "வீட்டு எண், தெரு, அடையாளம் மற்றும் அஞ்சல் குறியீட்டை அனுப்புங்கள்."},
	"pin":             {"Please check the six-digit delivery PIN.", "6 digit PIN check karke bhejiye.", "छह अंकों का पिनकोड जाँचकर भेजें।", "ஆறு இலக்க அஞ்சல் குறியீட்டைச் சரிபார்க்கவும்."},
	"confirm_address": {"Update the address to %s?", "Naya address %s confirm karein?", "क्या पता %s कर दें?", "முகவரியை %s என மாற்றலாமா?"},
	"morning":         {"morning", "subah", "सुबह", "காலை"}, "afternoon": {"afternoon", "dopahar", "दोपहर", "மதியம்"}, "evening": {"evening", "shaam", "शाम", "மாலை"},
	"reattempt":      {"Try delivery on %s, %s?", "%s ko %s delivery karein?", "%s को %s डिलीवरी करें?", "%s அன்று %s டெலிவரி செய்யலாமா?"},
	"rto":            {"Confirm return to sender?", "Parcel wapas bhejna confirm karein?", "पार्सल वापस भेजने की पुष्टि करें?", "பார்சலைத் திருப்பி அனுப்ப உறுதி செய்கிறீர்களா?"},
	"payment-mode":   {"Switch to prepaid so the carrier sends a payment link?", "Prepaid karein? Courier payment link bhejega.", "प्रीपेड करें? कूरियर भुगतान लिंक भेजेगा।", "முன்பணம் செலுத்தும் முறைக்கு மாற்றலாமா? கூரியர் இணைப்பை அனுப்பும்."},
	"processing":     {"Thanks. Checking with the carrier.", "Shukriya. Courier se check kar rahe hain.", "धन्यवाद। कूरियर से जाँच रहे हैं।", "நன்றி. கூரியரிடம் சரிபார்க்கிறோம்."},
	"opt_out":        {"Messages stopped.", "Messages band kar diye.", "संदेश बंद कर दिए हैं।", "செய்திகள் நிறுத்தப்பட்டன."},
	"close_politely": {"Sorry for the trouble. Our support team can help.", "Sorry, support team madad kar sakti hai.", "खेद है। सहायता टीम से संपर्क कर सकते हैं।", "மன்னிக்கவும். உதவிக் குழுவை அணுகலாம்."},
	"no_promise":     {"I cannot offer that. Try delivery again or return the parcel?", "Ye offer nahi kar sakte. Dobara delivery ya return?", "यह संभव नहीं है। दोबारा डिलीवरी या वापसी?", "அது சாத்தியமில்லை. மீண்டும் டெலிவரியா அல்லது திருப்பி அனுப்பவா?"},
	"redirect":       {"How can I help with this delivery?", "Delivery mein kya madad chahiye?", "डिलीवरी में क्या मदद चाहिए?", "டெலிவரிக்கு என்ன உதவி வேண்டும்?"},
	"clarify":        {"Please tell me exactly what you want changed.", "Kya badalna hai, bataiye.", "कृपया बताएँ क्या बदलना है।", "எதை மாற்ற வேண்டும் என்று சொல்லுங்கள்."},
	"remind":         {"Do you still need help with delivery?", "Delivery mein abhi bhi madad chahiye?", "डिलीवरी में अभी भी मदद चाहिए?", "டெலிவரிக்கு இன்னும் உதவி வேண்டுமா?"},
}

// CarrierReply describes the requested change, never the delivery outcome.
func (s Session) CarrierReply(applied bool) string {
	if applied {
		return s.choose("The carrier recorded your change.", "Courier ne aapka change record kar liya.", "कूरियर ने आपका बदलाव दर्ज कर लिया है।", "கூரியர் உங்கள் மாற்றத்தைப் பதிவு செய்துள்ளது.")
	}
	return s.choose("I couldn't verify the change. Please check with support.", "Change verify nahi hua. Support se check karein.", "बदलाव की पुष्टि नहीं हुई। कृपया सहायता टीम से संपर्क करें।", "மாற்றத்தை உறுதிப்படுத்த முடியவில்லை. உதவிக் குழுவை அணுகவும்.")
}
