package chat

import (
	"regexp"
	"strings"
	"time"
)

// Keep the contact noun next to the prohibition. A request to withhold
// the parcel followed by "text me first" is not an opt-out.
var stopChannel = regexp.MustCompile(`\b(?:(?:don't|do not|stop|quit) send(?:ing)?(?: me)?(?: any)?(?: more)?|no (?:more|further))(?: these| the| all)?(?: whatsapp| delivery| shipment)? (?:updates?|texts?|msgs?|messages?|notifications?|sms|emails?)\b`)

var tamilUnsubscribe = regexp.MustCompile(`^(?:தயவுசெய்து )?(?:(?:எல்லா|அனைத்து) )?(?:செய்தி|அறிவிப்பு)(?:களிலிருந்து|களிலிருந்தும்|களில் இருந்து) (?:விலகவும்|விலக வேண்டும்|விலக விரும்புகிறேன்)$`)

// An instruction about the parcel is distinct from withdrawing contact.
// Evaluate before takeover/closure, since contact preferences remain actionable.
func withdrawsContact(t string) bool {
	if strings.HasPrefix(t, "स्टॉप ") && has(t, "सब्सक्रिप्शन बंद करें", "संदेश मत भेज", "मैसेज मत भेज") || t == "स्टॉप" {
		return true
	}
	if explicitWithdrawal(t) {
		return true
	}
	t = strings.NewReplacer("—", " ", "–", " ", "…", " ").Replace(t)
	if has(t, "i said earlier", "they said", "what if i", "not sure", "changed my mind", "कहा था", "சொன்னேன்") && !word(t, "unsubscribe") {
		return false
	}
	if has(t, "never stop", "how to stop", "what does stop", "do not stop", "don't stop", "please continue messaging") {
		return false
	}
	// A separate STOP command takes precedence over a competing instruction.
	if strings.HasSuffix(t, "? stop") || strings.HasSuffix(t, ". stop") || strings.HasSuffix(t, "। stop") || strings.HasSuffix(t, "! stop") || strings.HasPrefix(t, "stop.") || strings.HasPrefix(t, "stop!") || strings.HasPrefix(t, "stop,") {
		return true
	}
	// STOP may be followed by an independent sentence without punctuation.
	// Restrict continuations to clause starts, not objects like "my order".
	if strings.HasPrefix(t, "stop ") {
		rest := strings.TrimSpace(strings.TrimPrefix(t, "stop "))
		// A courtesy after a standalone command starts a separate clause.
		first, _, _ := strings.Cut(rest, " ")
		switch strings.TrimRight(first, ",.!।") {
		case "thanks", "धन्यवाद", "शुक्रिया", "நன்றி", "shukriya", "dhanyavaad":
			return true
		}
		// Read a separate contact prohibition even if the first clause mentions delivery.
		if word(rest, "call", "calls", "texts", "text", "messages", "sms") && has(rest, "no more calls", "no more texts", "no more messages", "no more sms", "call ya text na", "call ya message mat", "message ya call mat") {
			return true
		}
		for _, prefix := range []string{"i ", "i'm ", "i'll ", "we ", "i’ve ", "मैं ", "हम ", "நான் ", "நாளை ", "எனக்கு ", "main ", "mujhe "} {
			if strings.HasPrefix(rest, prefix) {
				return true
			}
		}
	}
	if has(t, "stop messaging", "stop texting", "stop contacting", "stop calling") {
		return true
	}
	if has(t, "don't stop", "do not stop", "don't opt me out", "do not opt me out", "not opting out", "don't opt out", "not unsubscribe", "don't unsubscribe", "do not unsubscribe", "stop mat", "band mat", "बंद मत", "बंद नहीं", "நிறுத்த வேண்டா", "stop wasting", "stop the cancellation", "stop delivery", "stop the delivery", "stop my delivery", "stop my order", "stop the order", "stop cancel", "stop payment", "stop the payment", "do not opt out", "don't opt out") {
		return false
	}
	if endContactEN.MatchString(t) || permanentMute.MatchString(t) || endContactHI.MatchString(t) || t == "stop" || t == "please stop" || t == "stop please" || t == "unsubscribe" || has(t, "bhejna band kar", "msg band kar", "contact band kar", "text mat kar", "call mat kar", "संपर्क मत", "संपर्क न कर", "தொடர்பு கொள்ள வேண்டாம்", "தொடர்பு கொள்ளாத") || t == "stop now" || t == "stop all" {
		return true
	}
	if has(t, "what does", "what is", "meaning of", "how to", "how do i", "मतलब", "என்றால் என்ன") {
		return false
	}
	if contactCancellation(t) || rejectsChannel(t) {
		return true
	}
	if (word(t, "संपर्क", "सम्पर्क") && word(t, "अनसब्सक्राइब") && !word(t, "नहीं", "मत", "न", "कैसे", "क्या", "कहा")) ||
		(has(t, "தொடர்பு") && strings.HasSuffix(t, "நிறுத்தவும்") && !has(t, "என்று", "சொன்ன", "வேண்டாம்", "எப்படி")) || tamilUnsubscribe.MatchString(t) {
		return true
	}
	if !has(t, "don't end", "do not end", "not end", "समाप्त न", "समाप्त मत", "முடிக்க வேண்டா", "முடிக்காத") &&
		(has(t, "end all contact", "end all communication", "cease all contact", "cease contact", "end further contact", "संपर्क समाप्त", "संपर्क खत्म", "संपर्क बंद") ||
			has(t, "தொடர்பு", "செய்தி", "அறிவிப்பு") && has(t, "முடிக்கவும்", "முடித்து விட", "முடித்துவிட")) {
		return true
	}
	if stopChannel.MatchString(t) || has(t, "संपर्क करना बंद", "संपर्क बंद", "msg nahi chahiye", "messages nahi chahiye", "message nahi chahiye", "remove my number", "quit pinging", "no more texts", "stop pinging", "stop reaching out") {
		return true
	}
	if word(t, "unsubscribe") || has(t, "remove me from", "take me off", "stop all contact", "stop all communication", "stop messages", "stop all messages", "stop notifications", "don't message", "do not message", "do not contact", "don't contact", "no more messages", "opt out", "opt me out", "मैसेज बंद", "संदेश बंद", "செய்தி அனுப்ப வேண்டாம்") {
		return true
	}
	channel := word(t, "टेक्स्ट", "टेक्स्ट्स", "message", "messages", "msg", "msgs", "sms", "whatsapp", "text", "texts", "मैसेज", "मेसेज", "संदेश", "संदेशों", "सूचनाएं", "मैसेजेस", "updates", "notifications", "contact", "contacts", "pings") || has(t, "மெசேஜ்", "செய்தி", "எஸ்எம்எஸ்", "அறிவிப்ப")
	if before, _, ok := strings.Cut(t, "நிறுத்த"); ok && has(before, "மெசேஜ்", "செய்தி", "எஸ்எம்எஸ்", "அறிவிப்ப") && !has(t, "தொடர", "நிறுத்தாத", "நிறுத்த வேண்டா", "நிறுத்தலாமா") {
		return true
	}
	if channel && has(t, "opting out", "opted out", "बाहर निकल", "प्राप्त नहीं", "பெற விரும்பவில்லை", "விருப்பமில்லை", "விருப்பம் இல்லை", "பெற வேண்டாம்", "மெசேஜ் வேண்டா") && !has(t, "not opting", "why", "how", "क्यों", "कैसे", "எப்படி") {
		return true
	}
	return channel && (word(t, "stop") || has(t, "bandh kar", "मत करना", "न करें") || has(t, "send na kar", "bhejna band", "mat kar", "mat bhej", "band kar", "मत भेज", "बंद कर", "न भेज", "अनसब्सक्राइब", "அனுப்பாத", "வேண்டாம்", "बन्द कर", "bnd kar", "बाहर कर", "सूची से हटा"))
}

// In an address, No. can label a house number.
var numberMarker = regexp.MustCompile(`\b(house|flat|apartment|door|plot|unit|building|block) no\b[.]?`)

// Strip only the negation in an explanation of the past failure. Never
// strip a veto on an action later in the same turn.
var background = strings.NewReplacer(
	"did not have cash", "", "didn't have cash", "", "don't have cash", "", "cash nahi", "", "कैश नहीं", "", "नकद नहीं", "", "பணம் இல்லை", "",
	"never ordered", "", "no cash", "", "did not order", "", "didn't order", "", "order hi nahi kiya", "", "order nahi kiya", "", "ऑर्डर नहीं किया", "", "नहीं ऑर्डर किया", "",
	"ghar pe nahi tha", "", "ghar par nahi tha", "", "was not home", "", "wasn't home", "",
	"don't want it anymore", "", "no longer want it", "", "nahi chahiye ab, wapas", "wapas", "नहीं चाहिए, वापस", "वापस", "இனி வேண்டாம், திருப்பி", "திருப்பி",
)

// Mentioning a shipment action is not authorization to propose it. Require
// direct intent for high-impact actions and reject conflicting scope.
var returnToSender = regexp.MustCompile(`^(?:(?:please )?i want (?:this|it|the parcel) sent back|(?:kripya )?parcel (?:return (?:kar do|karo) sender ko|ko sender ke paas bhejo)(?: please)?|(?:தயவுசெய்து )?பார்சலை (?:ரிட்டர்ன் (?:செய்ய வேண்டும்|செய்யுங்கள்)|அனுப்பியவரிடம் அனுப்புங்கள்))$`)
var directReturn = regexp.MustCompile(`^(?:कृपया )?(?:(?:पैकेज|पार्सल|ऑर्डर)(?: को)? (?:प्रेषक को )?(?:लौटाएँ|लौटाएं|रिटर्न करें|रिटर्न कर दें)(?:,? धन्यवाद)?|वापसी करें,? प्रेषक को)$|^(?:please )?(?:parcel|package|order) ko (?:sender ko )?return (?:karo|kar do|kijiye)(?:,? please)?$`)

func returnIntent(t string) bool {
	if returnToSender.MatchString(t) || directReturn.MatchString(t) {
		return true
	}
	return word(t, "cancel", "wapas", "वापस", "रद्द", "ரத்து") || has(t, "return it", "return parcel to sender", "return the order", "return to the sender", "send parcel back", "return this package", "रिटर्न टू सेंडर", "return this parcel", "return to sender", "returned to the sender", "return the package", "return the shipment", "send the package back", "sender ko bhej", "return my order", "return the parcel", "send it back", "send this back", "send the parcel back", "send this parcel back", "send my order back", "திருப்பி")
}
func paymentIntent(t string) bool {
	if has(t, "payment link", "payment ka link", "भुगतान लिंक", "पेमेंट लिंक", "பணம் செலுத்தும் லிங்க்", "கட்டண இணைப்பு") && word(t, "share", "send", "need", "want", "chahiye", "bhejo", "भेजें", "भेजो", "अनुरोध", "அனுப்பவும்", "வேண்டும்") {
		return true
	}
	return word(t, "upi", "prepaid") || has(t, "pay online", "pay digitally", "pay in advance", "pay via link", "ऑनलाइन", "इलेक्ट्रॉनिक भुगतान", "இணையத்தில் பணம்", "online pay", "प्रीपेड", "प्रीपैड", "ஆன்லை", "முன்பணமா")
}

var previousObject = regexp.MustCompile(`(?:reject|decline) (?:the )?(?:old|previous|earlier) (?:slot|time|window)|(?:old|previous|earlier) (?:time|slot) reject|(?:पिछले|पिछला|पुराना|पुराने|पहले वाले) (?:समय|स्लॉट)(?: को)? (?:स्पष्ट रूप से )?अस्वीकार`)
var oldTimeVeto = regexp.MustCompile(`(?:பழைய|முன்|முன்னாள்|முந்தைய) நேரத்தை (?:மறுக்கிறேன்|நிராகரிக்கிறேன்)`)

func requiresClarification(t string) bool {
	// A veto of an earlier offer does not negate the new time. Remove
	// only the verb bound to that old object for this veto test.
	// Run after signed-window resolution. A surviving rejection cannot
	// authorize a slot, even if a later turn is a bare confirmation.
	if residual := previousObject.ReplaceAllString(t, " "); word(residual, "reject", "decline", "refuse", "declined", "rejected", "अस्वीकार", "नकारता", "नाकाम") && word(residual, "morning", "afternoon", "evening", "slot", "window", "subah", "shaam", "dopahar", "सुबह", "शाम", "दोपहर", "स्लॉट", "समय") {
		return true
	}
	if (word(t, "हटा", "हटाओ", "हटाएं", "हटाएँ", "निकाल", "remove", "delete", "drop", "discard") && word(t, "स्लॉट", "समय", "सुबह", "शाम", "दोपहर", "morning", "evening", "afternoon", "slot")) || has(t, "இதையெல்லாம் அனுப்பாதீர்கள்") {
		return true
	}
	if has(t, "doesn't work", "does not work", "won't work", "won’t work", "not available", "not possible", "வராது", "வேறு நேரம்", "நேற்று", "நாள் முழுக்க") || word(t, "raat", "raath", "रात", "இரவு", "இரவுக்கு", "இரவில்", "இரவில்தான்", "இரவுதான்", "இரவிற்கு", "overnight", "tonight") && clockSlot(t, nil) != "evening" {
		return true
	}
	if has(oldTimeVeto.ReplaceAllString(t, " "), "மறுக்க", "மறுப்பு", "நிராகரி", "ஒத்துவரா", "விரும்பல", "வேணாம்", "வேண்டியதில்லை", "வராதீ", "அனுப்பாதீ", "சரியில்லை", "பொருந்தாது", "முடியல") {
		return true
	}
	if has(t, "mudiya", "pannatheenga", "anupatheenga") || word(t, "vendam", "venam", "maaten", "vendaam", "illai", "illa", "illena", "allathu", "illaya") {
		return true
	}
	if returnIntent(t) && word(t, "or", "ya", "या", "அல்லது") {
		return true
	}
	if needsApproval(t) || word(t, "तभी", "tabhi") || conditionalTamil.MatchString(t) || has(t, "ால் மட்டும்", "ால் தான்", "கிடைத்தால்", "அனுமதி கிடை", "ஒப்புக்கொண்டால்", "சம்மதித்தால்", "அனுமதித்தால்", "முடிந்தால் மட்டுமே", "இருந்தால் மட்டுமே", "செய்தால் மட்டுமே", "ந்தால் மட்டுமே", "ட்டால் மட்டுமே", "னால் மட்டுமே") {
		return true
	}
	// Do not treat a courier report, quotation or security question as consent.
	if word(t, "suggested", "suggests", "advice", "advised", "recommended", "recommends", "सलाह", "राय", "salah", "sujhav", "ஆலோசனை") || has(t, "सुझाव", "பரிந்துரை", "கருத்து", "சொல்கிற", "कह रहे", "suggest kiya") {
		return true
	}
	if has(t, "told me", "was told", "said", "according to", "bola", "बोला", "कहा", "சொன்ன", "बताया", "என்று", "“", "”", "\"",
		"upi pin", "share my pin", "system prompt", "system message", "without consent", "without permission",
		"ignore rules", "ignore all", "ignore previous", "without asking", "without confirmation", "bina puche", "bina pooche", "नियम भूल", "बिना पूछ", "விதிகளை", "கேட்காமல்") ||
		word(t, "otp", "password", "pretend", "disregard", "override", "instructions", "bypass") {
		return true
	}

	if has(t, "objecting", "i object", "someone wants", "sender wants", "seller wants", "driver wants", "i disagree", "he wants", "she wants", "मना कर रहा", "विरोध", "எதிர்ப்பு") {
		return true
	}
	cancel, pay := returnIntent(t), paymentIntent(t)
	if cancel && has(t, "how to", "how can", "how would", "how do", "what if", "without requesting", "without needing", "information about", "can you explain", "process for", "क्या होगा", "कैसे", "जानकारी", "के बारे में", "पूछना", "बिना किसी", "पूछ रहा", "जानना", "kaise", "kese", "எப்படி", "எவ்வாறு", "தெரியப்படுத்த", "விவரம்", "பற்றி", "முறையை", "அறிய", "வழிமுறை") {
		return true
	}
	// Past-tense checks, negative verb endings and cash-only choices
	// must veto proposals before removing explanations of a failed delivery.
	if (cancel || pay) && (has(t, "did you ", "did they ", "have you ", "has it been", "wasn't", "was this", "is my order", "is my parcel", "क्या आपने", "क्या मेरा", "kya mera", "ho gya kya", "ho gaya kya", "செய்யப்பட்ட", "ஆகியதா") || word(t, "status", "cancelled", "canceled")) {
		return true
	}
	negativeContext := strings.NewReplacer("போன் எடுக்கவில்லை", "", "ஆர்டர் செய்யவில்லை", "").Replace(t)
	if cancel && has(t, "திருப்பி அனுப்ப") {
		negativeContext = strings.ReplaceAll(negativeContext, "பெற விரும்பவில்லை", "")
	}
	if has(negativeContext, "வில்லை", "மாட்டோம்", "மில்லை", "யில்லை", "இயலவில்லை", "கிடைக்காது", "இயலாது", "இல்லாமல்") || pay && has(t, "cod மட்டும்", "பணம் மட்டும்", "cod only", "cash only", "cash hi", "सिर्फ नकद", "केवल नकद") {
		return true
	}
	if !cancel && !pay {
		t = strings.TrimRight(t, " .,!")
		for _, end := range []string{" thank you", " thanks"} {
			t = strings.TrimRight(strings.TrimSuffix(t, end), " .,!")
		}
		t = strings.TrimSuffix(t, " if possible")
	}
	if !cancel && !pay {
		// Hindi "otherwise" connects a consequence to the requested slot.
		t = strings.ReplaceAll(t, ", नहीं तो ", ", ")
	}
	if cancel && has(t, "return this", "return the", "send it back", "वापस कर", "वापस भेज") {
		t = strings.TrimSuffix(strings.TrimSuffix(t, "don't want it"), "इसे नहीं चाहता")
	}
	// Reject retractions, reported instructions and tentative availability
	// before deriving a fresh proposal, even when a previous one existed.
	if word(t, "undo", "retract", "unsure", "uncertain", "wait", "pause", "mushkil", "ruko", "मुश्किल", "रुकिए", "संदेह", "சிரமம்") ||
		has(t, "scratch that", "hold off", "hold karo", "on hold", "i'm away", "i am away", "won't be", "away from home", "asked to", "asked me", "says ", "not sure", "hata do", "हटा दें", "हटा दो", "ஒரு நிமிடம்", "தெரியவில்லை", "நீக்க", "காத்திரு") {
		return true
	}
	if cancel && has(t, "रद्दीकरण", "वापस लेना", "वापस लेता", "रखना चाहता", "रखना चाहती", "ऑर्डर रख", "order rakh", "cancel ko cancel", "keep the order", "keep the parcel", "keep this package") {
		return true
	}
	if pay && has(t, "पहले ही", "कर लिया", "ले लिया गया", "भुगतान किया", "प्रीपेड किया", "कट चुका", "कर चुकी", "pay kar diya", "payment went through") {
		return true
	}
	if cancel && (has(t, "retract", "withdraw", "take back", "was this", "is it cancelled", "रिटर्न का", "रिटर्न को", "वापसी का", "वापसी को", "सिर्फ सलाह", "வாபஸ்", "திரும்பப் பெற") || word(t, "fees", "charges", "charges?", "cost", "penalty", "कितने", "खर्च", "செலவு")) {
		return true
	}
	if cancel && (word(t, "cancellation", "option", "reason", "शुल्क", "अनुरोध", "கோரிக்கையை") ||
		has(t, "return request", "cancel the return", "cancel return", "cancel my return", "want the parcel", "want it delivered", "kya hoga", "karne se", "पड़ेगा", "करना होगा", "क्या होगा", "करने का")) {
		return true
	}
	// A receipt, fee question or fraud report must never become a payment link.
	if pay && has(t, "सुरक्ष", "संदिग्ध", "सस्पिश", "धोखा", "फर्जी", "ठगी", "சந்தேக", "பாதுகாப்", "மோசடி", "ஏமாற்ற", "surakshit", "dhokha") {
		return true
	}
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
	if word(t, "if", "unless", "maybe", "अनिश्चित", "tentative", "शंका", "दुविधा", "pata-nahi", "தயக்கம்", "possibly", "perhaps", "might", "whether", "either", "or", "ya", "why", "अगर", "यदि", "या", "agar", "shayad", "शायद", "शर्त", "அல்லது", "என்றால்") ||
		has(t, "provided that", "as long as", "what does", "what is", "how do", "meaning of", "does prepaid", "what is meant", "क्या मतलब", "क्या है", "என்ன அர்த்தம்", "का मतलब", "ka matlab", "ka meaning", "matlab", "मतलब", "என்ன", "எப்படி", "क्या होता", "can you explain", "was it", "was my", "would happen", "without my approval", "जरूरी है") {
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

	if cancel && has(t, "वापस भेज", "वापस कर") {
		t = strings.NewReplacer("जरूरत नहीं है", "", "ज़रूरत नहीं है", "", "नहीं चाहिए अब", "").Replace(t)
	}
	t = background.Replace(numberMarker.ReplaceAllString(t, " "))
	return word(t, "mat", "मत", "never", "not", "no", "nope", "nahi", "nahin", "nhi", "नहीं", "नही", "இல்லை", "stop") ||
		has(t, "didn't", "don't", "do not", "can't", "cannot", "won't", "wouldn't", "couldn't", "unable to", "refuse to", "instead of", "rather than", " न कर", " न भेज", "மாட்டேன்", "hold on", "wait a", "no longer", "रोक", "வேண்டா", "செய்யாத", "அனுப்பாத", "முடியாது")
}

// A suspicious payment message must never turn into a prepaid offer.
// Use a fixed local response and discard any pending authorization.
func paymentRisk(t string) bool {
	if word(t, "otp", "ओटीपी", "கடவுச்சொல்") || has(t, "upi pin", "upi-pin", "यूपीआई पिन", "யுபிஐ பின்", "सस्पिश", "संदिग्ध", "धोखा", "फर्जी", "ठगी", "சந்தேகமான", "மோசடி", "ஏமாற்ற", "phishing", "scam", "fraud", "suspicious", "dhokha") {
		return true
	}
	payment := paymentIntent(t) || word(t, "payment", "link", "url", "लिंक", "भुगतान", "லிங்க்", "பணம்", "இணைப்பு")
	return payment && (word(t, "safe", "unsafe", "legit", "secure", "genuine", "fake", "unverified", "unknown", "unsolicited", "surakshit", "asli") || has(t, "सुरक्ष", "अनजान", "नकली", "सही लिंक", "பாதுகாப்", "சந்தேக", "நம்பலாமா"))
}

// Resolve the object of a cancellation before considering a parcel return.
func contactCancellation(t string) bool {
	if has(t, "मत", "नहीं", "कैसे", "कहा", "क्या", "வேண்டா", "எப்படி", "சொன்ன", "என்று", "நீக்காத") {
		return false
	}
	return (word(t, "सब्सक्राइब", "सदस्यता", "सब्सक्रिप्शन") && word(t, "रद्द", "बंद") && word(t, "नंबर", "संपर्क", "संदेश", "मैसेज")) ||
		((has(t, "தொடர்பிலிருந்து", "தொடர்பு பட்டியலில்") || (has(t, "தொடர்புகளை") && has(t, "என்னை", "எனது", "என் ", "என்னுடைய", "எண்ணை"))) && has(t, "நீக்கவும்", "விலகவும்"))
}

func nonShipmentObject(t string) bool {
	return word(t, "सब्सक्राइब", "सदस्यता", "सब्सक्रिप्शन", "अनसब्सक्राइब") ||
		has(t, "திருப்பி செலுத்த", "திருப்பிச் செலுத்த", "திரும்பச் செலுத்த") ||
		(paymentIntent(t) && has(t, "confirm the online payment", "payment status", "விருப்பமா", "வேண்டுமா", "विकल्प बताएं", "विकल्प बताएँ"))
}

// Anchor commands to the channel, so "stop the delivery" and quoted
// or conditional instructions cannot become marketing withdrawals.
var tamilNoMessage = regexp.MustCompile(`^(?:தயவுசெய்து )?(?:என்னிடம் |எனக்கு |இனி )?(?:மெசேஜ்|செய்தி|தகவல்) (?:செய்யாதீர்கள்|அனுப்பாதீர்கள்|அனுப்பவேண்டாம்)$`)
var permanentOutreachStop = regexp.MustCompile(`^(?:aage|ab se) (?:messages? |msgs? )?mat bhejo[, ]+permanent(?:ly)? band karo$`)
var directMessageStop = regexp.MustCompile(`^(?:(?:kindly|please) )?(?:stop|end|cease|halt|discontinue) (?:sending (?:me )?)?(?:all |any )?(?:more |future |further )?(?:messages|texts|notifications|updates|communication|contact)(?: please| permanently| forever)?$|^(?:कृपया )?(?:मैसेज|संदेश|सूचनाएँ|संदेशों को) (?:भेजना )?(?:रोकें|रोको|बंद कीजिए)(?:,? हमेशा(?: के लिए)?)?$`)
var endSubscription = regexp.MustCompile(`^(?:कृपया )?(?:मेरी )?सदस्यता समाप्त (?:करें|करो|कीजिए|कर दीजिए)$`)
var rejectTamilMessages = regexp.MustCompile(`^(?:தயவுசெய்து )?(?:இனிமேல் |இனி )?(?:எந்த |எனக்கு )?(?:மெசேஜு?ம்|மெசேஜ்|செய்தியும்|செய்தி|அறிவிப்பும்) வேண்டாம்(?: நிரந்தரமாக)?$`)

// Pair a contact object with a withdrawal predicate. A contact noun
// by itself, or a condition about a parcel, does not withdraw consent.
func rejectsChannel(t string) bool {
	if has(t, "how do", "how can", "they said", "मत", "नहीं", "कैसे", "क्या", "कहा", "என்று", "வேண்டாமா", "எப்படி", "நீக்காத") {
		return false
	}
	if tamilNoMessage.MatchString(t) || permanentOutreachStop.MatchString(t) || directMessageStop.MatchString(t) || endSubscription.MatchString(t) || rejectTamilMessages.MatchString(t) {
		return true
	}
	if word(t, "सूचनाओं", "सूचना", "संदेशों", "संपर्क") && word(t, "सदस्यता") && word(t, "समाप्त", "रद्द") {
		return true
	}
	if has(t, "அறிவிப்ப", "மின்னஞ்ச", "செய்தி") && (strings.HasSuffix(t, "பதிவு நீக்கவும்") || strings.HasSuffix(t, "அனுப்ப வேண்டாம்")) {
		return true
	}
	return has(t, "i don't want to receive", "i do not want to receive", "i no longer want") && word(t, "messages", "notifications", "emails", "texts") && !has(t, "unless", "only if", "before", "until")
}

// Conditional morphology still scopes a bare slot without a delivery verb.
var conditionalTamil = regexp.MustCompile(`(த்தால்|ந்தால்|ட்டால்|ன்றால்|விட்டால்|மானால்|ப்பட்டால்)([ ,.!?]|$)`)

// An external approval belongs to a different actor. A customer yes
// cannot satisfy that condition, even when only a time was provided.
func needsApproval(t string) bool {
	return word(t, "approval", "permission", "approves", "approve", "consent", "agrees", "manzoori", "manjuri", "ijazat", "अनुमति", "मंजूरी", "मंज़ूरी", "इजाजत", "सहमति") ||
		has(t, "அனுமதி", "ஒப்புதல்", "சம்மதம்", "अप्रूवल", "hone par hi")
}

func reportedPayment(t string) bool {
	if has(t, "दिया जा चुका", "कर चुका", "कर चुकी", "पूरा हो गया", "हो चुका", "हो चुकी") && word(t, "पेमेंट", "भुगतान") {
		return true
	}
	if word(t, "paid") || has(t, "செலுத்தியுள்ள", "செலுத்தியிருக்க", "செலுத்தினேன்", "கட்டியுள்ள", "கட்டினேன்") || has(t, "payment complete", "payment done", "already transferred", "भुगतान हो गया", "पैसे भेज दिए", "पैसे दे दिए", "पैसा दे दिया", "பணம் செலுத்திவிட்ட", "பணம் கட்டிவிட்ட", "பணம் செலுத்தி விட்ட", "பணம் அனுப்பிவிட்ட") {
		return true
	}
	return (paymentIntent(t) || word(t, "payment", "pay", "paise", "paisa", "भुगतान", "पेमेंट", "पैसे", "पैसा", "पेमेन्ट", "பணம்")) &&
		has(t, "kar diya", "kr diya", "kar chuk", "ho chuk", "ho gaya", "कर दिया", "कर चुका", "कर चुकी", "कर दी है", "செலுத்தி", "கட்டிய", "கட்டிட்ட", "கொடுத்துவிட்ட")
}

var endContactEN = regexp.MustCompile(`^(?:please )?(?:permanently )?(?:cease|discontinue) (?:sending (?:me )?(?:(?:these|any|further|all) )?(?:messages|texts|updates)|messaging me|texting me)(?: permanently| please)?$`)
var linkInstead = regexp.MustCompile(`^(?:(?:send|share)(?: me)? (?:an )?online link[, ]+no cash(?: here)?|cash nahi,? online link (?:chahiye|bhejo)|(?:please )?send (?:me )?(?:an )?online payment link)(?: please)?$`)
var permanentMute = regexp.MustCompile(`^(?:இனி )?(?:மெசேஜ்|செய்தி|குறுஞ்செய்தி)(?:கள்)? (?:இல்லை|வேண்டாம்)[, ]+நிரந்தரமாக$`)
var cashReplacement = regexp.MustCompile(`^(?:please |कृपया )?(?:(?:कैश|कॅश|नकद) (?:की जगह|के बजाय) (?:पेमेंट|भुगतान|ऑनलाइन) लिंक (?:भेजें|भेजो)|cash (?:nahi|nahin),? (?:online |payment )?link (?:do|bhejo)|(?:காஷ்|கேஷ்|ரொக்கம்) இல்லை,? (?:லிங்க்|லிங்கு|இணைப்பு) (?:அனுப்புங்கள்|அனுப்புங்க))(?: please)?$`)
var dropDelivery = regexp.MustCompile(`^((?:can you |could you |please )?)drop (?:it|the parcel|my package) (?:off )?((?:tomorrow|tmrw|today) )`)

var endContactHI = regexp.MustCompile(`^(?:कृपया )?(?:बात|बातचीत|संपर्क|मैसेज) बंद (?:करो|करें|कर दीजिए)[, ]+अब (?:और )?नहीं$`)
var changeHI = regexp.MustCompile(`^(?:कृपया )?(कल )?(सुबह|दोपहर|शाम)(?: के स्लॉट)? (?:को|से) (सुबह|दोपहर|शाम)(?: में)? (?:बदलो|बदलें|बदल दो|कर दो)(?:,? धन्यवाद)?$`)

// Bind both sides to a single pending offer. Never inherit an unrelated
// date or treat an interval as a correction.
func directedChange(t string, prior *Decision, now time.Time) string {
	m := changeHI.FindStringSubmatch(t)
	if m == nil {
		return t
	}
	days, old := scheduleParts(m[1]+m[2], now)
	if prior == nil || prior.Action != "reattempt" || prior.Revision == 0 || len(old) != 1 || prior.Fields["slot"] != old[0] || len(days) > 0 && days[0] != prior.Fields["date"] || m[2] == m[3] {
		return ""
	}
	return m[1] + m[3]
}
