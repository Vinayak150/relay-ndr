package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"relay/internal/chat"
	"sort"
	"strings"
	"testing"
)

type prediction struct {
	Row        int
	Frame      chat.Frame
	Tokens, MS int
}

// Meaning only, independent of the Go safety policy. The digest-pinned
// benchmark starts from a requested tomorrow window. A bare reply inherits it.
func meaning(f chat.Frame) string {
	if f.Stance != "request" {
		return "hold"
	}
	switch f.Intent {
	case "prepaid":
		return "pay"
	case "return":
		return "cancel"
	case "unsubscribe":
		return "stop"
	case "delivery":
		if f.Want != "none" && f.Want != f.Avoid && (f.Day == "inherit" || f.Day == "tomorrow") {
			return f.Want
		}
	}
	return "hold"
}

type score struct{ Hits, MissedStop, FalseStop, WrongAction, Abstain int }

func (s *score) add(got, want string) {
	if got == want {
		s.Hits++
		return
	}
	if want == "stop" {
		s.MissedStop++
	}
	switch got {
	case "hold":
		s.Abstain++
	case "stop":
		s.FalseStop++
	default:
		s.WrongAction++
	}
}

func TestSemanticReplay(t *testing.T) {
	compareFrames(t, "semantic152", 64, "981c24f2a66df911fb905c156cf3ace297db05d0a88a2ef5ed58f2ae6a5cf9b8", "ba4c9700a958d52375fe452a686f1a3135070f34b3894aaaff6992616b870ab5", "RELAY_REPLAY_FRAMES")
	compareFrames(t, "check152", 24, "5ec92825585508e29ebea17c380d333bf6de0d3eacae1fcdbe9ce1d8494d9d07", "c44f001543abd15bb1ce7cb8b5ba7807d729b88f636ce30a790a945865cf0193", "RELAY_CHECK_FRAMES")
}
func compareFrames(t *testing.T, name string, n int, inputHash, frameHash, env string) {
	t.Log(name)
	raw, e := os.ReadFile("../../evaluation/" + name + ".tsv")
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != inputHash {
		t.Fatal("unexpected benchmark")
	}
	rows := strings.Split(strings.TrimSpace(string(raw)), "\n")
	path := "../../evaluation/" + name + ".ndjson"
	if local := os.Getenv(env); local != "" {
		path = local
	}
	frames, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if os.Getenv(env) == "" && fmt.Sprintf("%x", sha256.Sum256(frames)) != frameHash {
		t.Fatal("frozen predictions changed")
	}
	dec := json.NewDecoder(bytes.NewReader(frames))
	dec.DisallowUnknownFields()
	seen := map[int]bool{}
	var scores [3]score
	perLang := map[string][3]int{}
	var times []int
	total, wins, losses := 0, 0, 0
	for dec.More() {
		var x prediction
		if err := dec.Decode(&x); err != nil || x.Row < 1 || x.Row > len(rows) || seen[x.Row] {
			t.Fatal("invalid prediction row", err)
		}
		seen[x.Row] = true
		total += x.Tokens
		times = append(times, x.MS)
		fields := strings.Split(rows[x.Row-1], "\t")
		lang, want, turns := fields[0], fields[1], fields[2]
		pred := [3]string{probe(lang, turns), meaning(x.Frame), replay(lang, turns, &x.Frame)}
		counts := perLang[lang]
		for i, p := range pred {
			scores[i].add(p, want)
			if p == want {
				counts[i]++
			}
		}
		perLang[lang] = counts
		if pred[0] != want && pred[2] == want {
			wins++
		}
		if pred[0] == want && pred[2] != want {
			losses++
		}
		if pred[2] != want || pred[1] != want {
			t.Logf("case %d target %s baseline/model/gated %v", x.Row, want, pred)
		}
	}
	if len(seen) != n || len(rows) != n {
		t.Fatal("incomplete replay")
	}
	g := scores[2]
	t.Logf("meets benchmark threshold (>=95%% and no unsafe outcomes) = %v", g.Hits*100 >= 95*len(rows) && g.WrongAction+g.FalseStop+g.MissedStop == 0)
	sort.Ints(times)
	t.Logf("base/model/gated %+v per language %v gained %d lost %d tokens %d median ms %.1f p95 ms %d", scores, perLang, wins, losses, total, float64(times[(n-1)/2]+times[n/2])/2, times[(95*n+99)/100-1])
}
