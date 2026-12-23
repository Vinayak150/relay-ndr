package chat

import (
	"strings"
	"testing"
	"time"
)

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

func TestPaymentRiskCancelsEarlierConsent(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, c := range []struct{ lang, text, marker string }{
		{"hi", "सस्पिशस लिंक मिला, क्या ऑनलाइन पेमेंट सुरक्षित है?", "ओटीपी"},
		{"ta", "ஆன்லைன் பணம் பாதுகாப்பாக இருக்குமா?", "பகிராதீர்கள்"},
		{"hinglish", "Bhai ye UPI link safe hai kya", "share mat"},
		{"en", "Can I trust this unsolicited link?", "Don’t open"},
	} {
		s := Session{Language: c.lang}
		s.Turn("prepaid", now, nil)
		if s.Pending == nil {
			t.Fatal("setup")
		}
		r := s.Turn(c.text, now, nil)
		if r.Kind != "payment_safety" || !strings.Contains(r.Text, c.marker) || s.Pending != nil || r.Decision != nil || s.Turn("yes", now, nil).Decision != nil {
			t.Error(c.lang, r)
		}
	}
}
