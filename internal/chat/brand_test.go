package chat

import (
	"strings"
	"testing"
)

func TestBrandPreservesSTOP(t *testing.T) {
	t.Setenv("RELAY_BRAND_POLICIES", `{"A":{"tone":"courteous","actions":["reattempt"],"languages":["hi"]}}`)
	p, e := LoadPolicy("A")
	if e != nil {
		t.Fatal(e)
	}
	s := Session{Language: p.Language("en"), Policy: p}
	if !strings.Contains(s.Open().Text, "क्षमा") {
		t.Fatal("tone")
	}
	if r := s.Turn("pay online", wed, nil); r.Kind != "handoff" || r.Decision != nil || !s.Taken {
		t.Fatal("brand action")
	}
	if r := s.Turn("STOP", wed, nil); r.Decision == nil || r.Decision.Action != "opt-out" {
		t.Fatal("STOP")
	}
	t.Setenv("RELAY_BRAND_POLICIES", `{"A":{"languages":[]}}`)
	if _, e = LoadPolicy("A"); e == nil {
		t.Fatal("invalid config")
	}
}
