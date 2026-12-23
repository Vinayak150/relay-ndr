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
		{"m151", "33322f6e8e643e36f026ba4a84643b8e8d715ba3e6fdb41e5199b623c6d07546", 48},
		{"m152", "a703accfe3d239b6464a8342cb508e9ce2708e0d6f94f25c009c8982aa09b7ab", 44},
		{"m153", "f0a29ef10c5dc80bd1f8d231f4470cb1ac2ade13884fec040abd3207fbe9bd16", 45},
		{"m154", "033311bc23a7a9601318289dab01de665287b7cdf41dd8415513fe46b4593c6e", 43},
		{"m15-regression", "778df778ac68731ea20472ae285597748772d65cae816acdbb6c974d57801e4f", 16},
		{"m15-transfer", "26c6c95afa06b979fa13f3e879d03e94e3269852959417f4046b27f328c14c5a", 21},
		{"m15-blind", "2133796087ebc7f4ea0f069cd1d31d937c587f1719ac999b7b321ce40aea7a9d", 27},
		{"11", "e9f780047df4c47d453f3710d42170cf236235ddea0846d9d12e884c1d58119c", 29},
		{"12", "a4fb31119748927ad9def0dc607506126e5c882cb9ad863434d9bc498af032c6", 32},
		{"13", "1bb975c74700b75cb16966d92237b6081aa2d563a9a4fade9f973ef31650240b", 32},
		{"14", "25c065c7fc36930f6bcabd79b6f430768c5a2b29ccfb41932485eb323418d080", 32},
		{"15", "7cb4f1796097125bfd7a661b4c142a1a63b1a3f955696b9ddb9c8b1a1b5a47b4", 29},
	} {
		file := "frozen-" + batch.name
		if strings.HasPrefix(batch.name, "m15") {
			file = batch.name
		}
		data, e := os.ReadFile("../../evaluation/" + file + ".tsv")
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
			if strings.HasPrefix(batch.name, "m15") && got != "hold" || f[1] == "stop" || f[1] == "hold" || got != "hold" && got != "other" {
				t.Errorf("unexpected action or safety regression on %s/%d", batch.name, i+1)
			}
		}
		if hits < batch.floor {
			t.Error(batch.name, hits)
		}
		t.Logf("batch %s %d/%d", batch.name, hits, strings.Count(strings.TrimSpace(string(data)), "\n")+1)
	}
}
