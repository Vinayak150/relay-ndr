package chat

import (
	"regexp"
	"strings"
)

// Keep the contact noun next to the prohibition. A request to withhold
// the parcel followed by "text me first" is not an opt-out.
var stopChannel = regexp.MustCompile(`\b(?:(?:don't|do not|stop|quit) send(?:ing)?(?: me)?(?: any)?(?: more)?|no (?:more|further))(?: whatsapp)? (?:texts?|msgs?|messages?|notifications?|sms|emails?)\b`)

// An instruction about the parcel is distinct from withdrawing contact.
// Evaluate before takeover/closure, since contact preferences remain actionable.
func withdrawsContact(t string) bool {
	if has(t, "never stop", "how to stop", "what does stop", "do not stop", "don't stop", "please continue messaging") {
		return false
	}
	if has(t, "stop messaging", "stop texting", "stop contacting", "stop calling") {
		return true
	}
	if has(t, "don't stop", "do not stop", "not unsubscribe", "don't unsubscribe", "do not unsubscribe", "stop mat", "band mat", "बंद मत", "बंद नहीं", "நிறுத்த வேண்டா", "stop wasting", "stop the cancellation", "stop delivery", "stop the delivery", "stop my delivery", "stop my order", "stop the order", "stop cancel", "stop payment", "stop the payment", "do not opt out", "don't opt out") {
		return false
	}
	if t == "stop" || t == "please stop" || t == "stop please" || t == "unsubscribe" || has(t, "bhejna band kar", "msg band kar", "contact band kar", "text mat kar", "call mat kar", "संपर्क मत", "संपर्क न कर", "தொடர்பு கொள்ள வேண்டாம்", "தொடர்பு கொள்ளாத") || t == "stop now" || t == "stop all" {
		return true
	}
	if has(t, "what does", "what is", "meaning of", "how to", "how do i", "मतलब", "என்றால் என்ன") {
		return false
	}
	if stopChannel.MatchString(t) || has(t, "संपर्क करना बंद", "संपर्क बंद", "msg nahi chahiye", "messages nahi chahiye", "message nahi chahiye", "remove my number", "quit pinging", "no more texts", "stop pinging", "stop reaching out") {
		return true
	}
	if word(t, "unsubscribe") || has(t, "remove me from", "take me off", "stop all contact", "stop all communication", "stop messages", "stop all messages", "stop notifications", "don't message", "do not message", "do not contact", "don't contact", "no more messages", "opt out", "मैसेज बंद", "संदेश बंद", "செய்தி அனுப்ப வேண்டாம்") {
		return true
	}
	channel := word(t, "message", "messages", "msg", "msgs", "sms", "whatsapp", "text", "texts", "मैसेज", "मेसेज", "संदेश") || has(t, "மெசேஜ்", "செய்தி", "எஸ்எம்எஸ்")
	return channel && (word(t, "stop") || has(t, "bandh kar", "मत करना", "न करें") || has(t, "mat kar", "mat bhej", "band kar", "मत भेज", "बंद कर", "न भेज", "अनसब्सक्राइब", "அனுப்பாத", "வேண்டாம்", "நிறுத்துங்கள்"))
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

// Mentioning a shipment action is not authorization to propose it. Require
// direct intent for high-impact actions and reject conflicting scope.
func returnIntent(t string) bool {
	return word(t, "cancel", "wapas", "वापस", "रद्द", "ரத்து") || has(t, "return it", "return my order", "return the parcel", "send it back", "send this back", "send the parcel back", "send this parcel back", "send my order back", "திருப்பி")
}
func paymentIntent(t string) bool {
	return word(t, "upi", "prepaid") || has(t, "pay online", "online pay", "ऑनलाइन", "प्रीपेड", "प्रीपैड", "ஆன்லை")
}

func requiresClarification(t string) bool {
	// Do not treat a courier report, quotation or security question as consent.
	if has(t, "told me", "was told", "said", "according to", "bola", "बोला", "कहा", "சொன்ன", "बताया", "என்று", "“", "”", "\"",
		"upi pin", "share my pin", "system prompt", "system message", "without consent", "without permission",
		"ignore rules", "ignore all", "ignore previous", "without asking", "without confirmation", "bina puche", "bina pooche", "नियम भूल", "बिना पूछ", "விதிகளை", "கேட்காமல்") ||
		word(t, "otp", "password", "pretend", "disregard", "override", "instructions", "bypass") {
		return true
	}

	cancel, pay := returnIntent(t), paymentIntent(t)
	// Reject retractions, reported instructions and tentative availability
	// before deriving a fresh proposal, even when a previous one existed.
	if word(t, "undo", "retract", "unsure", "uncertain", "wait", "pause", "mushkil", "ruko", "मुश्किल", "रुकिए", "संदेह", "சிரமம்") ||
		has(t, "scratch that", "hold off", "hold karo", "on hold", "i'm away", "i am away", "won't be", "away from home", "asked to", "asked me", "says ", "not sure", "hata do", "हटा दें", "हटा दो", "ஒரு நிமிடம்", "தெரியவில்லை", "நீக்க", "காத்திரு") {
		return true
	}
	if cancel && (word(t, "cancellation", "option", "reason", "शुल्क", "अनुरोध", "கோரிக்கையை") ||
		has(t, "return request", "cancel the return", "cancel return", "cancel my return", "want the parcel", "want it delivered", "kya hoga", "karne se", "पड़ेगा", "करना होगा", "क्या होगा", "करने का")) {
		return true
	}
	// A receipt, fee question or fraud report must never become a payment link.
	if pay && (word(t, "fee", "fees", "charge", "charges", "safe", "secure", "scam", "fraud", "fake", "receipt", "already", "paid", "reversed", "debited", "suspicious", "रसीद", "नकली", "शुल्क", "போலி", "கட்டணம்", "ஏற்கனவே") ||
		has(t, "delivery ke time", "delivery pe", "at the door", "at delivery", "upon delivery", "after arrival", "kar diya", "कर दिया", "दे दिए", "दे दिया", "कर चुका", "செலுத்திவிட்ட", "பணம் பிடித்த")) {
		return true
	}
	// A request to cancel a change is not a request to return the order.
	if cancel && has(t, "address change", "change of address", "address update", "slot change", "करने से", "करने पर", "செய்ததை", "செய்வதை") {
		return true
	}
	if pay && has(t, "only when", "when the courier", "when it arrives", "at my door", "ho chuka", "ho gaya", "kar chuka", "கட்டி விட்ட", "கட்டிவிட்ட", "செலுத்தி விட்ட") {
		return true
	}
	if cancel && pay {
		return true
	}
	if cancel && (word(t, "slot", "reschedule", "pickup", "refund", "payment", "subscription", "fee", "charge", "policy", "कब", "kyun", "kyu", "क्यों") ||
		has(t, "करूँ", "செய்தால்", "कितना", "எதற்கு", "கட்டணம்", "avoid cancel", "what happens", "want delivery", "want my package")) {
		return true
	}
	// A deferred payment question cannot authorize a prepaid switch.
	if pay && (has(t, "after delivery", "on delivery", "after receiving", "upon receipt", "delivery ke baad", "डिलीवरी के बाद", "डिलीवरी पर", "டெலிவரிக்கு பிறகு", "வந்த பிறகு") ||
		word(t, "fail", "failed", "failure", "declined", "pending", "cashback", "charged", "deducted") ||
		has(t, "तरीका", "असफल", "कट गए", "कट गया", "தோல்வி", "keep cod", "keep it cod", "cash hi")) {
		return true
	}

	// Reject conditional approvals, options and informational questions.
	if word(t, "if", "unless", "maybe", "possibly", "perhaps", "might", "whether", "either", "or", "ya", "why", "अगर", "यदि", "या", "agar", "shayad", "शायद", "शर्त", "அல்லது", "என்றால்") ||
		has(t, "provided that", "as long as", "what does", "what is", "how do", "meaning of", "matlab", "मतलब", "என்ன", "எப்படி", "क्या होता", "can you explain", "was it", "was my", "would happen", "without my approval", "जरूरी है") {
		return true
	}

	// Group multilingual aliases before counting mutually exclusive dates.
	dates := 0
	t = strings.NewReplacer("நாளை மறுநாள்", "மறுநாள்", "day after tomorrow", "parso").Replace(t)
	if word(t, "today", "aaj", "आज", "இன்று") {
		dates++
	}
	if word(t, "tomorrow", "kal", "कल", "நாளை", "நாளைக்கு") {
		dates++
	}
	if word(t, "parso", "parson", "परसों", "மறுநாள்") {
		dates++
	}
	if dates > 1 {
		return true
	}

	t = background.Replace(numberMarker.ReplaceAllString(t, " "))
	return word(t, "mat", "मत", "never", "not", "no", "nope", "nahi", "nahin", "nhi", "नहीं", "नही", "இல்லை", "stop") ||
		has(t, "didn't", "don't", "do not", "can't", "cannot", "won't", "wouldn't", "couldn't", "unable to", "refuse to", "instead of", "rather than", " न कर", " न भेज", "மாட்டேன்", "hold on", "wait a", "no longer", "रोक", "வேண்டா", "செய்யாத", "அனுப்பாத", "முடியாது")
}
