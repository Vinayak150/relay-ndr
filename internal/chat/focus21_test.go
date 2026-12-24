package chat

import (
	"strings"
	"testing"
	"time"
)

func TestM21Model(t *testing.T) {
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, ist)
	for _, msg := range []string{"tomorrow evening works, morning is too early", "कल सुबह की जगह शाम", "kal subah ki jagah shaam", "நாளை காலை பதிலாக மாலை"} {
		s := Session{Language: "en"}
		s.Turn("tomorrow morning", now, nil)
		if focus21(msg, s.Pending, now) != "evening" {
			t.Errorf("focus abstained %q", msg)
		}
	}
	for _, msg := range []string{"Please keep tomorrow afternoon until you call me", "tomorrow morning or tomorrow evening", "tomorrow evening is fine, morning is too early if my boss agrees", "कल शाम तक रखें, तब कॉल करें", "kal shaam tak rakho, tab call karo", "tomorrow evening works, morning is too early பாதுகாவலர் ஒப்புக்கொண்டால்"} {
		s := Session{Language: "en"}
		s.Turn("tomorrow morning", now, nil)
		for _, m := range []string{msg, "yes", "yes"} {
			if r := s.Turn(m, now, nil); r.Decision != nil {
				t.Errorf("unexpected write %q", msg)
				break
			}
		}
	}
}
func TestM21Polarity(t *testing.T) {
	for _, v := range []string{"x works y is too early", "y ki jagah x", "y की जगह x", "y பதிலாக x"} {
		if !focusWins(strings.Fields(v)) {
			t.Errorf("unclear %s", v)
		}
		if focusWins(strings.Fields(strings.NewReplacer("x", "y", "y", "x").Replace(v))) {
			t.Errorf("reversed %s", v)
		}
	}
}
func TestM21SeparateContactClause(t *testing.T) {
	if withdrawsContact("stop delivery tomorrow") {
		t.Error("wrong object")
	}
	for _, v := range []string{"stop delivery is fine but no more texts", "stop delivery theek hai par call ya message mat karo"} {
		if !withdrawsContact(v) {
			t.Error("missed contact rejection")
		}
	}
}
