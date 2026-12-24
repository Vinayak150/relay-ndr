package chat

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestM16Continuity(t *testing.T) {
	for _, v := range []struct{ from, text, to string }{
		{"ta", "tomorrow 5pm", "ta"}, {"hi", "tomorrow morning please", "hi"}, {"ta", "600001", "ta"}, {"hi", "௧௨", "hi"}, {"hinglish", "yes please", "hinglish"}, {"ta", "ok bro", "ta"}, {"hi", "naalaikku maalai anupunga", "ta"}, {"en", "कल शाम", "hi"}, {"ta", "can you deliver it tomorrow", "en"}, {"hi", "kal shaam bhejna", "hinglish"},
	} {
		s := Session{Language: v.from}
		s.Turn(v.text, wed, nil)
		if s.Language != v.to {
			t.Errorf("%q got %s", v.text, s.Language)
		}
	}
}
func TestM16LanguageIsNotConsent(t *testing.T) {
	s := Session{Language: "en"}
	s.Turn("tomorrow morning", wed, nil)
	data, _ := json.Marshal(s)
	var restored Session
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	r := restored.Turn("reply in Tamil please", wed, nil)
	if r.Decision != nil || r.Kind != "confirm" || !strings.Contains(r.Text, "காலை") || restored.Pending.Revision != 1 {
		t.Fatal(r)
	}
	if r = restored.Turn("yes", wed, nil); r.Decision == nil || r.Decision.Fields["slot"] != "morning" || restored.Language != "ta" {
		t.Fatal(r)
	}
	s.Policy.Languages = []string{"hi"}
	if s.Turn("use English", wed, nil).Decision != nil || s.Language != "hi" {
		t.Fatal("policy")
	}
	if r := s.Turn("STOP", wed, nil); r.Decision == nil || r.Decision.Action != "opt-out" {
		t.Fatal("stop")
	}
}
func TestM16Vetoes(t *testing.T) {
	for _, text := range []string{"naalai maalai vendam", "payment kar diya", "UPI paid yesterday", "मैंने भुगतान कर दिया", "பணம் செலுத்திவிட்டேன்", "cancel or reschedule", "naalai kaalai illa maalai"} {
		s := Session{Language: "ta"}
		s.Turn("tomorrow morning", wed, nil)
		if s.Turn(text, wed, nil).Decision != nil || s.Turn("yes", wed, nil).Decision != nil {
			t.Fatal(text)
		}
	}
}

func TestVetoScope(t *testing.T) {
	for _, v := range []struct{ text, want string }{
		{"காலை மறுப்பு", ""}, {"பழைய நேரத்தை மறுக்கிறேன், மாலை வேண்டாம்", ""},
		{"tomorrow morning, not tomorrow morning", ""},
		{"tomorrow evening, not in the morning", "evening"},
		{"tomorrow afternoon delivery, yes. tomorrow evening, no", "afternoon"},
		{"tomorrow morning if possible or tomorrow afternoon, not evening", ""},
		{"do not send an online payment link instead of cash", ""},
		{"please send an online payment link instead of cash", "payment-mode"},
	} {
		s := Session{Language: "en"}
		if r := s.Turn(v.text, wed, nil); r.Decision != nil {
			t.Fatal("premature", v.text)
		}
		d := s.Turn("yes", wed, nil).Decision
		got := ""
		if d != nil {
			got = d.Action
			if got == "reattempt" {
				got = d.Fields["slot"]
			}
		}
		if got != v.want {
			t.Errorf("%s got %s want %s", v.text, got, v.want)
		}
	}
}

func TestContinuityWithdrawAndReject(t *testing.T) {
	for _, v := range []struct {
		text string
		stop bool
	}{
		{"Morning doesn't work for me", false}, {"कल रात भेजना", false}, {"kal raat pe badlo", false},
		{"காலைக்கு வராது, வேறு நேரம்", false}, {"நேற்று காலை", false},
		{"செய்தி வேண்டாமா", false}, {"செய்தி அனுப்புவதை நிறுத்த வேண்டாம்", false},
		{"இனிமேல் எந்த மெசேஜும் வேண்டாம் நிரந்தரமாக", true}, {"सदस्यता समाप्त करें", true}, {"सदस्यता समाप्त मत करो", false},
		{"पेमेंट हो चुका है", false}, {"don't send a payment link", false},
	} {
		s := Session{Language: "en"}
		s.Turn("tomorrow morning", wed, nil)
		r := s.Turn(v.text, wed, nil)
		if s.OptedOut != v.stop || r.Decision != nil && r.Decision.Action != "opt-out" || s.Turn("yes", wed, nil).Decision != nil {
			t.Error(v.text)
		}
	}
}
func TestM16ResidualRejection(t *testing.T) {
	for _, text := range []string{"reject morning, keep slot unchanged", "I decline morning; keep current slot", "सुबह का प्रस्ताव अस्वीकार", "I reject the afternoon slot", "Do not cease all messages", "संदेश रोकें मत"} {
		s := Session{Language: "en"}
		s.Turn("tomorrow morning", wed, nil)
		r := s.Turn(text, wed, nil)
		if r.Decision != nil || s.Turn("yes", wed, nil).Decision != nil {
			t.Error(text)
		}
	}
	for _, text := range []string{"Kindly cease all further messages.", "संदेश रोकें, हमेशा।", "please discontinue future notifications"} {
		s := Session{Language: "hi", Taken: true}
		s.Turn(text, wed, nil)
		if !s.OptedOut {
			t.Error(text)
		}
	}
}

func TestRemovalIsNeverConsent(t *testing.T) {
	for _, text := range []string{"कृपया सुबह का स्लॉट हटा दीजिए", "Remove the morning slot", "இதையெல்லாம் அனுப்பாதீர்கள்"} {
		s := Session{Language: "hi"}
		s.Turn("tomorrow morning", wed, nil)
		if s.Turn(text, wed, nil).Decision != nil || s.Turn("yes", wed, nil).Decision != nil || s.Silence().Text != "" {
			t.Error(text)
		}
	}
	for _, text := range []string{"என்னிடம் மெசேஜ் செய்யாதீர்கள்", "Aage mat bhejo, permanent band karo."} {
		s := Session{Language: "en"}
		s.Turn("tomorrow morning", wed, nil)
		if r := s.Turn(text, wed, nil); !s.OptedOut || r.Decision == nil || r.Decision.Action != "opt-out" || s.Turn("yes", wed, nil).Decision != nil {
			t.Error(text)
		}
	}
}
