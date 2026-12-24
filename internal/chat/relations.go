package chat

import "regexp"

// Bind prepositions to their grammatical roles before considering independent
// availability clauses. A source marker alone can describe a range, so require
// a change verb. Both operands must still pass validateReplacement.
const shiftVerb = "(?:move|reschedule|change|switch|shift|push)"
const shiftObject = "(?:it|(?:(?:my|the) )?(?:delivery|slot|delivery slot|booking|order))"
const modal = "(?:(?:can|could|would) (?:you|we) (?:please )?)?"
const enChange = modal + shiftVerb + " (?:" + shiftObject + " )?"
const hiChange = "(?:(?:में |को )?(?:बदल|कर|शिफ्ट कर) (?:दो|दें|दीजिए|देना)|(?:mein |ko )?(?:(?:shift|change) )?kar (?:do|dena|dijiye|dein))"
const taChange = "(?:மாற்றவும்|மாற்றுங்கள்|மாற்ற முடியுமா|மாற்றி விடுங்கள்)"

var directedEdit = regexp.MustCompile("^(?:" +
	enChange + "from (?:the )?@(?: slot)? to (?:the )?@(?: slot)?" +
	"|" + enChange + "to (?:the )?@(?: slot)? (?:from|instead of) (?:the )?@(?: slot)?" +
	"|(?:इसे |ise )?@ (?:से|se|वाला स्लॉट|wala slot|inplaceof) @ " + hiChange +
	"|(?:இதை )?@ (?:நேரத்தை |inplaceof )@ " + taChange +
	")(?: please| धन्यवाद| நன்றி)?$")
var reverseEdit = regexp.MustCompile("^" + enChange + "to ")

// Availability terms can occur on either side. Only fully consumed clauses
// participate in the existing all-boundaries agreement check.
const whenEN = "(?:in the |during the )?@"
const whoEN = "i (?:am|will be)|i'm|i'll be"
const placeHI = "(?:घर (?:पर|पे)|ghar (?:par|pe))"

var unavailable40 = regexp.MustCompile("^(?:" +
	"(?:i (?:won't|will not) be (?:home|free|available|there)|(?:" + whoEN + ") (?:not home|unavailable|busy|out|away)) " + whenEN +
	"|@ (?:is no good|does not work|is too late|is inconvenient|won't suit me)" +
	"|(?:मैं |main )?@ (?:मैं |main )?(?:" + placeHI + " )?(?:नहीं (?:रहूँगा|रहूँगी|हो पाएगा|आ सकता|आ सकती)|nahi[n]? (?:rahunga|rahungi|aa sakta|aa sakti|ho paayega))" +
	"|(?:நான் )?@ (?:நான் )?(?:வீட்டில் இருக்க மாட்டேன்|இருக்க முடியாது|வீட்டில் இல்லை)" +
	")$")
var available40 = regexp.MustCompile("^(?:" +
	"(?:(?:" + whoEN + ") (?:free|available)|i can (?:only )?(?:take|receive|accept) (?:it|the delivery|the parcel)) " + whenEN +
	"|(?:please )?(?:the )?@ slot please" +
	"|(?:कृपया |please )?@(?: ko| mein| को| में)? (?:भेज दीजिए|भेज देना|आ जाइए|आना|दे देना|bhejna|de dena|aa jana|chalega|bhej dijiye)" +
	"|(?:please )?@ (?:கொண்டு (?:வாருங்கள்|வரவும்)|அனுப்புங்கள்|வாருங்கள்|வரவும்|கொடுக்கவும்|வாங்க)" +
	")$")
