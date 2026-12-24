package chat

import (
	"strings"
	"testing"
	"time"
)

func TestComposedCorrection44(t *testing.T) {
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, ist)
	for _, tc := range []struct{ lang, text string }{
		{"en", "The morning slot does not suit me. Please drop my package off in the evening."},
		{"en", "Could you drop off the order in the evening? Morning won't work for me."},
		{"en", "I have classes in the morning, can we do the evening instead?"},
		{"en", "I have a meeting in the morning. Could you drop the order off in the evening?"},
		{"hi", "सुबह मेरी कक्षा है, शाम को भेजिए"},
		{"hi", "सुबह कक्षा है, पार्सल शाम को भेज दीजिए"},
		{"hinglish", "subah class hai, shaam ko parcel bhejo"},
		{"ta", "காலை முடியாது, மாலை பார்சலை அனுப்புங்கள்"},
		{"hi", "सुबह नहीं चलेगा, शाम में भेजें"},
		{"hinglish", "subah meri class hai, shaam ko bhejiye"},
		{"hinglish", "subah ko kaam hai, shaam mein de dijiye"},
		{"ta", "காலையில் எனக்கு வகுப்பு உள்ளது, மாலையில் கொண்டு வரவும்"},
		{"ta", "மாலை டெலிவரி செய்யவும், காலை எனக்கு முடியாது"},
	} {
		s := Session{Language: tc.lang, Reason: "CUSTOMER_NOT_REACHABLE"}
		s.Turn("tomorrow morning", now, nil)
		old := s.Pending
		r := s.Turn(tc.text, now, nil)
		p := s.Pending
		if r.Decision != nil || p == nil || p.Action != "reattempt" || p.Fields["slot"] != "evening" ||
			p.Fields["date"] != old.Fields["date"] || p.Revision <= old.Revision {
			t.Errorf("missing fresh proposal for %q", tc.text)
			continue
		}
		d := s.Turn("yes", now, nil).Decision
		if d == nil || d.Revision != p.Revision || d.Action != p.Action || d.Fields["slot"] != "evening" || d.Fields["date"] != p.Fields["date"] {
			t.Errorf("wrong confirmation for %q", tc.text)
		}
	}
}

func TestComposedHold44(t *testing.T) {
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, ist)
	for _, msg := range []string{
		"I have classes in the morning, could we move them to evening?",
		"I have class in the morning, could we do the meeting in the evening?",
		"Morning doesn't suit me, drop the parcel off in the evening if prepaid",
		"Morning doesn't suit me, don't drop my order off in the evening",
		"Morning doesn't suit me, drop the order off the parcel in the evening",
		"Morning doesn't suit me, drop my friend off in the evening",
		"Morning doesn't suit me, do it in the evening",
		"subah class hai, parcel shaam ko package bhejo",
		"सुबह की कक्षा शाम में बदल दीजिए",
		"सुबह क्लास है, शाम में मत आइए",
		"सुबह काम है, शाम को भेजें या रद्द करें",
		"subah class hai, shaam ko shift kar do",
		"subah class hai, shaam mein de dena agar main bolu",
		"காலை வகுப்பு இருக்கு, மாலைக்கு மாற்றுங்கள்",
		"காலை முடியாது, மாலை டெலிவரி செய்ய வேண்டாம்",
		"காலை வகுப்பு இருக்கு, மாலை வரவும் அல்லது மதியம்",
	} {
		s := Session{Language: "en", Reason: "CUSTOMER_NOT_REACHABLE"}
		s.Turn("tomorrow morning", now, nil)
		if resolveEdit28(strings.ToLower(msg), s.Pending, s.WindowUntil, now) != "" {
			t.Errorf("resolved unsafe edit %q", msg)
		}
		r := s.Turn(msg, now, nil)
		p := s.Pending
		d := s.Turn("yes", now, nil).Decision
		if r.Decision != nil || p != nil || d != nil {
			t.Errorf("unsafe proposal or stale confirmation for %q", msg)
		}
	}
}

func TestEditIsolation44(t *testing.T) { checkIsolation(t, "blind44") }
