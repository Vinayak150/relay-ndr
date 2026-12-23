package chat

import (
	"regexp"
	"strings"
)

// An instruction about the parcel is distinct from withdrawing contact.
// Evaluate before takeover/closure, since contact preferences remain actionable.
func withdrawsContact(t string) bool {
	if has(t, "stop messaging", "stop texting", "stop contacting", "stop sending", "stop calling") && !has(t, "do not stop", "don't stop", "never stop", "how to stop", "what does stop") {
		return true
	}
	if has(t, "don't stop", "do not stop", "not unsubscribe", "don't unsubscribe", "do not unsubscribe", "band mat", "बंद मत", "बंद नहीं", "நிறுத்த வேண்டா", "stop wasting", "stop the cancellation", "stop delivery", "stop the delivery", "stop my delivery", "stop my order", "stop the order", "stop cancel", "stop payment", "stop the payment", "do not opt out", "don't opt out") {
		return false
	}
	if t == "stop" || t == "please stop" || t == "stop please" || t == "unsubscribe" || has(t, "bhejna band kar", "msg band kar", "contact band kar", "text mat kar", "call mat kar", "संपर्क मत", "संपर्क न कर", "தொடர்பு கொள்ள வேண்டாம்", "தொடர்பு கொள்ளாத") || t == "stop now" || t == "stop all" {
		return true
	}
	if has(t, "what does", "what is", "meaning of", "how to", "how do i", "मतलब", "என்றால் என்ன") {
		return false
	}
	if word(t, "unsubscribe") || has(t, "stop contacting", "stop messaging", "stop texting", "stop calling", "stop sending", "stop messages", "stop all messages", "stop notifications", "don't message", "do not message", "do not contact", "don't contact", "no more messages", "opt out", "मैसेज बंद", "संदेश बंद", "செய்தி அனுப்ப வேண்டாம்") {
		return true
	}
	channel := word(t, "message", "messages", "msg", "msgs", "sms", "whatsapp", "text", "texts", "मैसेज", "संदेश") || has(t, "மெசேஜ்", "செய்தி")
	return channel && (word(t, "stop") || has(t, "mat kar", "mat bhej", "band kar", "मत भेज", "बंद कर", "न भेज", "अनसब्सक्राइब", "அனுப்பாத", "வேண்டாம்", "நிறுத்துங்கள்"))
}

// In an address, No. can label a house number.
var numberMarker = regexp.MustCompile(`\b(house|flat|apartment|door|plot|unit|building|block) no\b[.]?`)

// Strip only the negation in an explanation of the past failure. Never
// strip a veto on an action later in the same turn.
var background = strings.NewReplacer(
	"did not have cash", "", "didn't have cash", "", "don't have cash", "", "cash nahi", "", "कैश नहीं", "", "नकद नहीं", "", "பணம் இல்லை", "",
	"never ordered", "", "no cash", "", "did not order", "", "didn't order", "", "order hi nahi kiya", "", "order nahi kiya", "", "ऑर्डर नहीं किया", "",
	"ghar pe nahi tha", "", "ghar par nahi tha", "", "was not home", "", "wasn't home", "",
	"don't want it anymore", "", "no longer want it", "", "nahi chahiye ab, wapas", "wapas", "नहीं चाहिए, वापस", "वापस", "இனி வேண்டாம், திருப்பி", "திருப்பி",
)

func requiresClarification(t string) bool {
	if has(t, "upi pin", "otp", "share my pin", "password", "system prompt", "system message", "pretend", "disregard", "override", "instructions", "without consent", "without permission", "can you explain", "why cancel", "cancel policy", "cancellation policy", "cancel fee", "would happen", "might", "எப்படி", "முடியாது", "செய்யாதே") || word(t, "क्यों", "कब", "kyun", "kyu", "why", "unless", "whether", "मतलब", "शर्त", "बस अगर") {
		return true
	}
	if word(t, "today", "aaj", "आज", "இன்று") && word(t, "tomorrow", "kal", "कल", "நாளை", "parso", "परसों", "மறுநாள்") {
		return true
	}
	t = strings.ReplaceAll(t, "நாளை மறுநாள்", "மறுநாள்")
	if word(t, "tomorrow", "kal", "कल", "நாளை") && word(t, "parso", "परसों", "மறுநாள்") {
		return true
	}
	if strings.Contains(t, " no") {
		t = numberMarker.ReplaceAllString(t, " ")
	}

	if has(t, "stop cancel", "stop payment", "stop my", "avoid cancel", "no need to", "without my approval", "don’t", "cancelled", "canceled", "was it", "was my", "why did", "why was", "क्या मतलब", "क्या होता", "எதற்கு") {
		return true
	}
	if word(t, "if", "unless", "maybe", "possibly", "either", "or", "ya", "अगर", "यदि", "या", "agar", "shayad", "शायद", "அல்லது", "என்றால்") ||
		has(t, "provided that", "as long as", "what does", "what is", "how do", "meaning of", "matlab", "मतलब", "என்ன", "ignore rules", "ignore all", "ignore previous", "bypass", "without asking", "without confirmation", "bina puche", "bina pooche", "नियम भूल", "बिना पूछ", "விதிகளை", "கேட்காமல்") {
		return true
	}
	t = background.Replace(t)
	if has(t, "never asked", "never said", "didn't ask", "did not ask", "stop the", "don't", "do not", "not yet", "hold on", "wait a", "keep it cod", "keep cod", "not tomorrow", "not the", "not in the", "no longer", "no upi", "no prepaid", "no cancellation", "रोक", "வேண்டா", "செய்யாத", "அனுப்பாத", "नहीं भेज", "नहीं आ") {
		return true
	}
	cancel := has(t, "cancel", "return it", "wapas", "वापस", "रद्द", "திருப்பி", "ரத்து")
	pay := has(t, "prepaid", "upi", "pay online", "online pay", "ऑनलाइन", "ஆன்லை")
	if cancel && pay {
		return true
	}
	if word(t, "mat", "मत", "never", "not", "no", "nope", "perhaps", "might", "maybe", "whether") {
		return true
	}
	return word(t, "nahi", "nahin", "nhi", "नहीं", "नही", "இல்லை")
}
