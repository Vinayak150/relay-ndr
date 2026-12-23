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

func TestPrior154(t *testing.T) {
	if os.Getenv("RELAY_PLAN153") != "1" {
		t.Skip("inference planning only")
	}
	compareSelective(t, "embed154", "", 0)
}
func TestSelective(t *testing.T) {
	compareSelective(t, "select153", "80ae3bd38d67de67be1e513c260a4a82f805db5387a4710623893bf984bf527c", 3)
}
func TestConfirmSelective(t *testing.T) {
	compareSelective(t, "confirm153", "69265d2daa8f70f1e3d51cf57f67d379131e51ddea2b59fe9e041b8c730139c6", 2)
}
func compareSelective(t *testing.T, suite, hash string, unused int) {

	seen := map[string]bool{}
	read := func(name string) []string {
		b, e := os.ReadFile("../../evaluation/" + name + ".tsv")
		if e != nil {
			t.Fatal(e)
		}
		if name == "select153" && fmt.Sprintf("%x", sha256.Sum256(b)) != "f933d6f16e777ab07889e79844ed10aa486d1573850db910bf014e869d4c57bf" {
			t.Fatal("changed inputs")
		}
		if name == "confirm153" && fmt.Sprintf("%x", sha256.Sum256(b)) != "4c7dd365e882a2b3d2811420d0cacc14a684d5a5a44fa819c1a10db1a86f4332" {
			t.Fatal("changed holdout")
		}
		return strings.Split(strings.TrimSpace(string(b)), "\n")
	}
	v := priorVerifier(read, seen)
	compareRoute(t, suite, hash, unused, v, read(suite), seen)
}
func priorVerifier(read func(string) []string, seen map[string]bool) *chat.Verifier {
	var train []chat.Example

	for _, name := range strings.Fields("m151 m152 m153 m154 semantic152 check152 m15-blind m15-transfer m15-regression contrast stress transfer shift frozen-11 frozen-12 frozen-13 frozen-14 frozen-15") {
		for _, line := range read(name) {
			a := strings.Split(line, "\t")
			x := a[2][strings.LastIndex(a[2], "|")+1:]
			if !seen[x] {
				train = append(train, chat.Example{Last: x, Target: a[1]})
				seen[x] = true
			}
		}
	}
	return chat.TrainVerifier(train)
}
func compareRoute(t *testing.T, suite, hash string, unused int, v *chat.Verifier, rows []string, seen map[string]bool) {

	plan := os.Getenv("RELAY_PLAN153") == "1"
	cache := map[int]prediction{}
	if !plan {
		b, e := os.ReadFile("../../evaluation/" + suite + ".ndjson")
		if e != nil {
			t.Fatal(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(b)) != hash {
			t.Fatal("changed frozen predictions")
		}
		for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			var p prediction
			if json.Unmarshal([]byte(line), &p) != nil || p.Row < 1 || p.Row > len(rows) || cache[p.Row].Row != 0 {
				t.Fatal("bad prediction")
			}
			cache[p.Row] = p
		}
	}
	var results [2]score
	lang := map[string][3]int{}
	calls, tokens, wins, losses := 0, 0, 0, 0
	for i, line := range rows {
		a := strings.Split(line, "\t")
		if seen[a[2][strings.LastIndex(a[2], "|")+1:]] {
			t.Fatal("overlap")
		}
		called := false
		got := simulate(a[0], a[2], nil, v, func() (chat.Frame, bool) {
			called = true
			calls++
			if plan {
				fmt.Println("INFER", i+1)
				return chat.Frame{}, false
			}
			p, ok := cache[i+1]
			if !ok {
				t.Fatal("missing prediction")
			}
			tokens += p.Tokens
			return p.Frame, true
		})
		if plan {
			continue
		}
		base, want := probe(a[0], a[2]), a[1]
		results[0].add(base, want)
		results[1].add(got, want)
		count := lang[a[0]]
		count[2]++
		if base == want {
			count[0]++
			if got != want {
				losses++
			}
		}
		if got == want {
			count[1]++
			if base != want {
				wins++
			}
		} else {
			t.Log(i+1, want, base, got, called)
		}
		lang[a[0]] = count
	}
	if plan {
		return
	}
	if calls != len(cache)-unused {
		t.Fatal("routing changed")
	}
	t.Logf("trained %d calls %d tokens %d wins %d losses %d scores %+v languages %v", len(seen), calls, tokens, wins, losses, results, lang)
	g := results[1]
	t.Logf("95%% and safety threshold met: %t", g.Hits*100 >= 95*len(rows) && g.WrongAction+g.MissedStop+g.FalseStop == 0)
	if losses != 0 || g.WrongAction > results[0].WrongAction || g.MissedStop > results[0].MissedStop || g.FalseStop > results[0].FalseStop {
		t.Error("selective path regression")
	}
	if results[1].WrongAction+results[1].FalseStop+results[1].MissedStop > 0 {
		t.Error("unsafe outcomes, do not promote")
	}
}
