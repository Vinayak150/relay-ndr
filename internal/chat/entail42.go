package chat

import (
	"math"
	"regexp"
	"strings"
	"time"
)

// Match whole lexical units. Negation is licensed only inside an
// unambiguous absence predicate. Never skip an unrecognized token.
var units42 = []struct {
	tag byte
	re  *regexp.Regexp
}{
	{'T', unit42("(?:(?:in|during|for|to) the |(?:for|to|the) )?@(?: slot| ko| mein| me| में| को| நேரத்தில்)?")},
	{'P', unit42("please|kindly|kripya")},
	{'Q', unit42("(?:(?:can|could|would) (?:you|we)|kya aap|क्या आप|நீங்கள்)")},
	{'A', unit42("(?:no one|nobody) (?:(?:will be|is) )?(?:at )?home|(?:no one|nobody)'s (?:at )?home|there (?:won't be anyone|will be no one) (?:at )?home|i (?:won't|will not) be (?:at )?home|i'm not (?:at )?home")},
	{'H', unit42("ghar (?:par|pe|mein|me)|घर (?:पर|पे|में)|வீட்டில்|வீட்ல")},
	{'N', unit42("koi|कोई|யாரும்|யாருமே")},
	{'X', unit42("nahin? (?:hoga|rahega|hai|rahunga|rahungi)|नहीं (?:होगा|रहेगा|है|रहूँगा|रहूँगी)|இருக்க மாட்டார்கள்|இருக்க மாட்டாங்க|இருக்க மாட்டேன்|இருக்கமாட்டேன்|இருக்கமாட்டாங்க|இல்லை|இல்ல")},
	{'V', unit42("i prefer")},
	{'S', unit42("i'll be|i will be|i am|i'm|i have to|i have|i've got|i|main|mujhe|meri|mera|मैं|मुझे|मेरी|मेरा|நான்|எனக்கு")},
	{'M', unit42("(?:(?:in|at) (?:a |the )?|a )?(?:meetings?|class|classes|मीटिंग|बैठक|மீட்டிங்|கூட்டம்)")},
	{'W', unit42("at work|at the office|in the office|working|work|office|kaam|काम|ऑफिस|दफ्तर|வேலை|ஆபீஸ்")},
	{'B', unit42("busy|away|out|बाहर हूँ|व्यस्त हूँ|व्यस्त|bahar hoon|பிஸி")},
	{'C', unit42("mein hoon|mein hun|hoon|hun|में हूँ|हूँ|hai|hoga|है|होगी|होगा|இருக்கு|இருக்கிறது|உள்ளது|இருக்கும்")},
	{'F', unit42("free|available|can receive it|can take it|उपलब्ध हूँ")},
	{'G', unit42("works(?: for me)?|is fine|would be better|is better|theek hai|chalega|ठीक है|चलेगा|சரி|நல்லது")},
	{'V', unit42("deliver|send|bring|drop off|come|try again|reattempt delivery|reattempt|reschedule|schedule|shift|move|switch|do|make it")},
	{'O', unit42("it|(?:the |my )?(?:parcel|package|delivery|slot|order)|ise|इसे|இதை")},
	{'D', unit42("डिलीवरी|डिलीवर|டெலிவரி")},
	{'R', unit42("kar (?:do|dena|dein|dijiye|dijiyega|sakte (?:ho|hain))|karo|karein|कर (?:दो|दें|देना|दीजिए|दीजिये|सकते हैं)|करें|செய்யவும்|செய்யுங்கள்|செய்ய முடியுமா|பண்ணுங்க")},
	{'L', unit42("de (?:dena|do|dijiye)|दे (?:देना|दीजिए)|देना|bhej (?:do|dena|dein|dijiye|dijiyega)|aa (?:jana|jaiye)|भेज (?:दो|दें|देना|दीजिए|दीजिये)|आ जाइए|आना|அனுப்பவும்|அனுப்புங்கள்|அனுப்புங்க|அனுப்ப முடியுமா|கொண்டு வாருங்கள்|வாருங்கள்|வரவும்|வாங்க|தாருங்கள்|கொடுங்கள்|கொடுங்க|தர முடியுமா|கொடுக்க முடியுமா")},
	{'I', unit42("instead")},
}

func unit42(s string) *regexp.Regexp { return regexp.MustCompile("^(?:" + s + ")(?: |$)") }

// Limit inference to a single assertion or speech act per span.
var frame42 = regexp.MustCompile(`^(?:T?(?:A|S?T?HX|HT?NX|NT?HX|S?T?[MWB]C?|SF|G|O|H|N|C)T?|P?Q?P?(?:VO?T|TQ?P?VO?|O?TP?(?:[DVO]?R|L)|T)I?P?)$`)

func features42(s string) string {
	// Keep the pronoun as an object so a second object fails the frame.
	s = strings.ReplaceAll(s, "drop it off", "drop off it")
	var tags []byte
scan:
	for s != "" {
		for _, u := range units42 {
			if part := u.re.FindString(s); part != "" {
				tags = append(tags, u.tag)
				s = s[len(part):]
				continue scan
			}
		}
		return ""
	}
	t := string(tags)
	if strings.Count(t, "T") != 1 || !frame42.MatchString(t) {
		return ""
	}
	// Pool correlated arguments into their predicate before fitting and
	// scoring. An object by itself is neutral, but it is not a second,
	// independent observation against the verb that governs it.
	if strings.Contains(t, "X") {
		return "X"
	}
	if strings.ContainsAny(t, "VRL") {
		return strings.ReplaceAll(t, "O", "")
	}
	if strings.ContainsAny(t, "MWB") {
		return strings.ReplaceAll(t, "C", "")
	}
	return t
}

// Multinomial naive Bayes over masked clause features, equal priors.
// Rows are independent examples of rejection, request and neutral context.
const evidence42 = "AHNXMWBCFGVODRL"

var model42 = fit42()

func fit42() [3][256]float64 {
	var weights [3][256]float64
	for y, row := range []string{
		"i have meetings @|@ i'm working|i'll be busy @|@ i am busy|nobody is home @|@ no one will be at home|मेरी @ मीटिंग है|@ मुझे काम है|घर पर कोई नहीं रहेगा @|@ office hai|@ meri meeting hai|@ koi ghar pe nahi hoga|@ main ghar par nahi rahunga|@ எனக்கு வேலை உள்ளது|@ மீட்டிங் இருக்கு|@ வீட்டில் யாரும் இல்லை|@ நான் வீட்டில் இருக்க மாட்டேன்",
		"kindly bring my parcel @|could we reschedule @|please deliver it @|please make it @|@ works for me|i'm free @|i prefer @|@ भेज दीजिए|please @ डिलीवरी करें|@ ठीक है|@ deliver kar dena|@ aa jana|@ chalega|@ அனுப்ப முடியுமா|@ அனுப்புங்க|@ டெலிவரி செய்யுங்கள்|@ சரி",
		"@|the delivery @|@ my parcel|the slot @|delivery @|@ ghar pe|@ घर पर|@ வீட்டில்|@ कोई|@ koi|@ யாரும்|@ hai|@ है|@ இருக்கு",
	} {
		var n float64
		for _, clause := range strings.Split(row, "|") {
			features := features42(clause)
			if features == "" {
				panic("invalid masked training clause")
			}
			for _, f := range features {
				if !strings.ContainsRune(evidence42, f) {
					continue
				}
				weights[y][f]++
				n++
			}
		}
		for _, i := range evidence42 {
			weights[y][i] = math.Log((weights[y][i] + 0.2) / (n + 0.2*float64(len(evidence42))))
		}
	}
	return weights
}

func entail42(s string) editRole {
	var score [3]float64
	for _, f := range features42(s) {
		for y := range score {
			score[y] += model42[y][f]
		}
	}
	for y, role := range []editRole{rejectWindow, requestWindow} {
		if score[y]-math.Max(score[1-y], score[2]) > 1.0 {
			return role
		}
	}
	return 0
}

// A calendar conflict needs a complete assertion followed by an explicit
// shipment request. A generic scheduling verb could refer to the event.
func calendar42(s string) bool {
	return word(s, "class", "classes", "meeting", "meetings", "मीटिंग", "बैठक")
}

const eventEN42 = `i(?: have|'ve got|(?: am|'m| will be|'ll be) in) (?:a |the )?(?:class|classes|meetings?)`

var meetingReason42 = regexp.MustCompile(`^(?:` +
	`(?:@ ` + eventEN42 + `|` + eventEN42 + ` (?:in the )?@)` +
	`|(?:मेरी @(?: में| को)?|@(?: में| को)?(?: मेरी)?) (?:मीटिंग|बैठक) है` +
	`|(?:meri @(?: mein| ko| me)?|@(?: mein| ko| me)?(?: meri)?) meeting hai)$`)

var deliveryRequest42 = regexp.MustCompile(`^(?:` +
	`(?:(?:can|could|would) you )?(?:please )?(?:(?:bring|deliver|send|drop off)(?: it| (?:the |my )?(?:parcel|package|order))?|drop it off) (?:in the )?@(?: instead)?` +
	`|(?:इसे )?@(?: में| को)? (?:डिलीवरी कर|डिलीवर कर|भेज) (?:देना|दें|दो|दीजिए|दीजिये)` +
	`|(?:ise )?@(?: mein| ko| me)? (?:deliver kar|delivery kar|bhej) (?:dena|do|dein|dijiye|dijiyega))$`)

// A preference about a window can amend the current delivery proposal.
// Never treat a bare window or a generic "move it" as a preference.
var preference43 = regexp.MustCompile("^(?:@ (?:works for me|would be better|is better|is fine)|i prefer @)$")

func calendarPair42(left, right string) bool {
	preference := word(left, "class", "classes") && preference43.MatchString(right)
	return meetingReason42.MatchString(left) && (deliveryRequest42.MatchString(right) || preference) &&
		entail42(left) == rejectWindow && entail42(right) == requestWindow
}

func meetingContext42(raw string, p *Decision, deadline int64, now time.Time) string {
	if p == nil || len(raw) > 650 || !calendar42(strings.ToLower(raw)) {
		return raw
	}
	t := strings.Join(strings.Fields(contrastTerms.Replace(strings.ToLower(raw))), " ")
	if resolveEdit28(t, p, deadline, now) == "" {
		return raw
	}
	for i, r := range t {
		if r != ' ' {
			continue
		}
		left := editMention.ReplaceAllString(t[:i], "@")
		right := editMention.ReplaceAllString(transition.ReplaceAllString(t[i+1:], ""), "@")
		if !calendarPair42(left, right) {
			continue
		}
		window := editMention.FindString(t[:i])
		if strings.Contains(left, " है") {
			return window + " काम है" + t[i:]
		}
		if strings.HasSuffix(left, " hai") {
			return window + " kaam hai" + t[i:]
		}
		return "i am busy in the " + window + t[i:]
	}
	return raw
}
