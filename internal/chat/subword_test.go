package chat

import "testing"

func TestSubwordCues(t *testing.T) {
	for text, want := range map[string]string{"morninng": "morning", "afternooon": "afternoon", "eveninng": "evening", "shaamm": "evening", "மாலையிலே": "evening", "दोपहरमें": "afternoon", "building": "", "delivering": "", "mournful": ""} {
		if got := slotCues.predict(text, .64, .14); got != want {
			t.Errorf("%s got %s want %s", text, got, want)
		}
	}
	for _, text := range []string{"paymant completed", "transaction sucessful", "cancellation chargess", "पैसे भेज दिए हैं", "payment kar chukaa", "பணம் செலுத்திவிட்டேனே"} {
		if intentCues.predict(text, .72, .12) != "hold" {
			t.Errorf("missed hold %s", text)
		}
	}
}
