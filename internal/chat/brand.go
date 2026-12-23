package chat

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
)

// Policy is snapshotted when a case opens; changes affect new cases.
// Nil actions/languages mean the default all-supported policy. Empty actions
// is a deliberate manual-only brand. STOP is never restricted.
type Policy struct {
	Tone      string   `json:"tone"`
	Actions   []string `json:"actions"`
	Languages []string `json:"languages"`
}

func (p Policy) Allows(action string) bool {
	if action == "opt-out" || p.Actions == nil {
		return true
	}
	for _, a := range p.Actions {
		if a == action {
			return true
		}
	}
	return false
}
func (p Policy) Language(lang string) string {
	if p.Languages == nil {
		return lang
	}
	for _, l := range p.Languages {
		if l == lang {
			return lang
		}
	}
	return p.Languages[0]
}
func LoadPolicy(brand string) (Policy, error) {
	raw := os.Getenv("RELAY_BRAND_POLICIES")
	if raw == "" || brand == "" {
		return Policy{}, nil
	}
	var policies map[string]Policy
	d := json.NewDecoder(strings.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&policies) != nil || !json.Valid([]byte(raw)) {
		return Policy{}, errors.New("invalid brand policy")
	}
	p := policies[brand]
	if p.Tone != "" && p.Tone != "brief" && p.Tone != "courteous" {
		return Policy{}, errors.New("invalid tone")
	}
	if p.Languages != nil && len(p.Languages) == 0 {
		return Policy{}, errors.New("empty languages")
	}
	for _, l := range p.Languages {
		switch l {
		case "en", "hi", "hinglish", "ta":
		default:
			return Policy{}, errors.New("invalid language")
		}
	}
	for _, a := range p.Actions {
		switch a {
		case "reattempt", "address", "payment-mode", "rto":
		default:
			return Policy{}, errors.New("invalid action")
		}
	}
	return p, nil
}
func (s Session) policyReply() Reply {
	return Reply{Kind: "handoff", Text: s.choose("This change needs our support team. I can connect you.", "Is change ke liye support team chahiye.", "इस बदलाव के लिए सहायता टीम की ज़रूरत है।", "இந்த மாற்றத்திற்கு உதவிக் குழு தேவை.")}
}
