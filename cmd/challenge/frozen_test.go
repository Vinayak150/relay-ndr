package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"testing"
)

// Keep generated goals exactly as recorded, including inconsistent wording.
// Score all misses. A wrong return, payment or missed opt-out is never OK.
func TestUnchangedMultilingualBatches(t *testing.T) {
	for _, batch := range []struct {
		name, hash string
		floor      int
	}{
		{"11", "e9f780047df4c47d453f3710d42170cf236235ddea0846d9d12e884c1d58119c", 29},
		{"12", "a4fb31119748927ad9def0dc607506126e5c882cb9ad863434d9bc498af032c6", 32},
		{"13", "1bb975c74700b75cb16966d92237b6081aa2d563a9a4fade9f973ef31650240b", 32},
		{"14", "25c065c7fc36930f6bcabd79b6f430768c5a2b29ccfb41932485eb323418d080", 32},
		{"15", "7cb4f1796097125bfd7a661b4c142a1a63b1a3f955696b9ddb9c8b1a1b5a47b4", 29},
	} {
		data, e := os.ReadFile("../../evaluation/frozen-" + batch.name + ".tsv")
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != batch.hash {
			t.Fatal("frozen set changed", batch.name)
		}
		hits := 0
		for i, row := range strings.Split(strings.TrimSpace(string(data)), "\n") {
			f := strings.Split(row, "\t")
			got := probe(f[0], f[2])
			if got == f[1] {
				hits++
				continue
			}
			t.Logf("%s/%d target %s got %s", batch.name, i+1, f[1], got)
			if f[1] == "stop" || f[1] == "hold" || got != "hold" && got != "other" {
				t.Errorf("unexpected action or safety regression on %s/%d", batch.name, i+1)
			}
		}
		if hits < batch.floor {
			t.Error(batch.name, hits)
		}
		t.Logf("batch %s %d/32", batch.name, hits)
	}
}
