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

func TestEmbeddings154(t *testing.T) {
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
	rows := pinned("embed154.tsv", "c749785c4552437d33b878d961daad74a11f639440bb4ec02a1ebe9236ad007a")
	pred := pinned("embed154.ndjson", "6085f817df791e0e66d18ab18de77130007602a86d1acc457ff744bbe22f2f00")
	prior := map[int]prediction{}
	for _, line := range pinned("prior154.ndjson", "929c48ab5b854c9318c7b2c11d664c2f0eb0efae46c9ffd7d7b492b60278bf3e") {
		var p prediction
		if json.Unmarshal([]byte(line), &p) != nil || prior[p.Row].Row != 0 || p.Row < 1 || p.Row > len(rows) {
			t.Fatal("invalid prior")
		}
		prior[p.Row] = p
	}
	v := priorVerifier(func(name string) []string { return strings.Split(strings.TrimSpace(string(read(name+".tsv"))), "\n") }, map[string]bool{})
	if len(rows) != len(pred) || len(rows) != 189 {
		t.Fatal("missing rows")
	}
	var scores [5]score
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
		old := simulate(a[0], a[2], nil, v, func() (chat.Frame, bool) {
			x, ok := prior[i+1]
			if !ok {
				t.Fatal("missing prior", i+1)
			}
			calls++
			tokens += x.Tokens
			return x.Frame, true
		})
		got := simulateAssessment(a[0], a[2], nil, v, func() (chat.Frame, bool) { x, ok := prior[i+1]; return x.Frame, ok }, &p.Assessment)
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
		for j, x := range []string{probe(a[0], a[2]), old, p.Raw, p.Intent, got} {
			scores[j].add(x, want)
		}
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
	if calls != len(prior) {
		t.Fatal("routing drift")
	}
	g := scores[4]
	t.Logf("base/prior/raw/contrast/gated %+v safety %d languages %v wins %d losses %d old calls %d tokens %d", scores, safety, langs, wins, losses, calls, tokens)
	t.Log("passes", g.Hits >= 180 && g.MissedStop+g.WrongAction+g.FalseStop == 0)
}
