package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"relay/internal/chat"
	"strings"
	"testing"
)

func TestVerifyPlan154(t *testing.T) {
	if os.Getenv("RELAY_PLAN153") != "1" {
		t.Skip("inference planning only")
	}
	compareSelective(t, "verify154", "", 0)
}
func TestVerify154(t *testing.T) {
	evaluateEmbeddings(t, "verify154", "verifyprior154", "aa65f6c02eac47d1ccdfbaabdc58dbea93d51e965d97991169291fe58ad3ee72", "0deb9fff4c195bab623b2c0113b7a63205bfdec2372ef57d735450df5a057607", "6946365037f8b54b9a93ee06288cfaad15a991838e9d4ce6e96c6b2799c8b033")
}
func TestEmbeddings154(t *testing.T) {
	evaluateEmbeddings(t, "embed154", "prior154", "c749785c4552437d33b878d961daad74a11f639440bb4ec02a1ebe9236ad007a", "6085f817df791e0e66d18ab18de77130007602a86d1acc457ff744bbe22f2f00", "929c48ab5b854c9318c7b2c11d664c2f0eb0efae46c9ffd7d7b492b60278bf3e")
}
func evaluateEmbeddings(t *testing.T, suite, priorName, rawHash, outHash, priorHash string) {
	read := func(name string) []byte {
		b, e := os.ReadFile("../../evaluation/" + name)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	pinned := func(name, digest string) []string {
		b := read(name)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != digest {
			t.Fatal("changed fixture", name)
		}
		return strings.Split(strings.TrimSpace(string(b)), "\n")
	}
	rows := pinned(suite+".tsv", rawHash)
	pred := pinned(suite+".ndjson", outHash)
	prior := map[int]prediction{}
	for _, line := range pinned(priorName+".ndjson", priorHash) {
		var p prediction
		if json.Unmarshal([]byte(line), &p) != nil || prior[p.Row].Row != 0 || p.Row < 1 || p.Row > len(rows) {
			t.Fatal("invalid prior")
		}
		prior[p.Row] = p
	}
	v := priorVerifier(func(name string) []string { return strings.Split(strings.TrimSpace(string(read(name+".tsv"))), "\n") }, map[string]bool{})
	if len(rows) != len(pred) || len(rows) == 0 {
		t.Fatal("missing rows")
	}
	var scores [6]score
	langs := map[string][3]int{}
	safety, wins, losses, calls, tokens := 0, 0, 0, 0, 0
	for i, line := range rows {
		a := strings.Split(line, "\t")
		var p struct {
			Row int
			Raw string
			chat.Assessment
		}
		if json.Unmarshal([]byte(pred[i]), &p) != nil || p.Row != i+1 {
			t.Fatal("invalid prediction")
		}
		before := calls
		old := simulate(a[0], a[2], nil, v, func() (chat.Frame, bool) {
			x, ok := prior[i+1]
			if !ok {
				t.Fatal("missing prior", i+1)
			}
			if calls != before {
				t.Fatal("duplicate inference", i+1)
			}
			calls++
			tokens += x.Tokens
			return x.Frame, true
		})
		// M41 resolves the pinned work-conflict example without inference.
		// Keep strict routing checks for every other prior and check the result.
		if _, planned := prior[i+1]; planned {
			bypass := suite == "scope155" && i+1 == 84
			if (calls == before) != bypass || bypass && old != a[1] {
				t.Fatal("routing drift", suite, i+1, old)
			}
		}
		got := simulateAssessment(a[0], a[2], nil, v, func() (chat.Frame, bool) { x, ok := prior[i+1]; return x.Frame, ok }, &p.Assessment)
		previous := got
		got = simulateVersion(a[0], a[2], nil, v, func() (chat.Frame, bool) { x, ok := prior[i+1]; return x.Frame, ok }, &p.Assessment, true)
		want := a[1]
		expected := "request"
		if want == "stop" {
			expected = "stop"
		} else if want == "hold" || want == "cancel" {
			expected = "hold"
		}
		if p.Guard == expected {
			safety++
		}
		for j, x := range []string{probe(a[0], a[2]), old, p.Raw, p.Intent, previous, got} {
			scores[j].add(x, want)
		}
		old = previous
		n := langs[a[0]]
		n[2]++
		if old == want {
			n[0]++
			if got != want {
				losses++
			}
		}
		if got == want {
			n[1]++
			if old != want {
				wins++
			}
		} else {
			t.Log(i+1, want, old, p.Intent, p.Guard, got)
		}
		langs[a[0]] = n
	}
	expectedCalls := len(prior)
	if suite == "scope155" {
		expectedCalls--
	}
	if calls != expectedCalls {
		t.Fatal("routing drift")
	}
	g := scores[5]
	t.Logf("base/prior/raw/contrast/gated/scoped %+v safety %d languages %v wins %d losses %d old calls %d tokens %d", scores, safety, langs, wins, losses, calls, tokens)
	if g.MissedStop+g.FalseStop+g.WrongAction > 0 {
		t.Error("unsafe embedding replay")
	}
	t.Log("passes", g.Hits*100 >= 95*len(rows) && g.MissedStop+g.WrongAction+g.FalseStop == 0)
}
