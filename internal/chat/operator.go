package chat

// Operators choose approved replies. They cannot construct carrier actions.
func (s Session) OperatorText(action string) string {
	switch action {
	case "checking":
		return s.choose("I'm checking the shipment status.", "Main shipment ka status check kar raha hoon.", "मैं आपके पार्सल की स्थिति जाँच रहा हूँ।", "உங்கள் பார்சலின் நிலையைச் சரிபார்க்கிறேன்.")
	case "clarify":
		return s.choose("What would you like to change about this delivery?", "Delivery mein kya badalna hai?", "आप डिलीवरी में क्या बदलना चाहते हैं?", "இந்த டெலிவரியில் என்ன மாற்ற விரும்புகிறீர்கள்?")
	case "wait":
		return s.choose("Please give me a moment to review this.", "Review ke liye thoda samay dijiye.", "कृपया जाँच के लिए थोड़ा समय दें।", "சரிபார்க்கச் சிறிது நேரம் தரவும்.")
	}
	return ""
}
