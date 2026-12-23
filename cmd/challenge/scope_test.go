package main

import (
	"os"
	"testing"
)

func TestPlan155(t *testing.T) {
	if os.Getenv("RELAY_PLAN153") != "1" {
		t.Skip("inference planning only")
	}
	compareSelective(t, "scope155", "", 0)
}
func TestScope155(t *testing.T) {
	evaluateEmbeddings(t, "scope155", "prior155", "914dcd007e1adc9f290c68e9ff06b8fcf26a149d130c18ae6331bc060ebaf649", "beb7cee4c1766f1076335045e1db7dc5108095827b5cda7146501ec71cbd3647", "c321f3ee507cb333d098dc129ef7f3d2d51f75631ffbdd405166d862e789cbb5")
}
