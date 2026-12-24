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
