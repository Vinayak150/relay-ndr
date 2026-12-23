package recovery

import (
	"os"
	"relay/internal/voice"
	"testing"
	"time"
)

func TestIsolatedPBX(t *testing.T) {
	root := os.Getenv("RELAY_ISOLATED_SPOOL")
	if root == "" {
		t.Skip("requires isolated PBX")
	}
	r, c, _ := setupCase(t)
	ctx := t.Context()
	c.NDR = "no-reply"
	if _, e := r.Open(ctx, c, Opening{Language: os.Getenv("RELAY_SIP_LANGUAGE")}); e != nil {
		t.Fatal(e)
	}
	if _, e := r.DB.Exec(ctx, "UPDATE relay_sessions SET outreach_due=NULL WHERE tenant=$1 AND ndr<>$2", c.Tenant, c.NDR); e != nil {
		t.Fatal(e)
	}
	pbx := voice.LocalPBX{Root: root}
	for _, advance := range []time.Duration{time.Hour, 3 * time.Hour} {
		if ok, e := r.SilenceOne(ctx, c.Tenant, time.Now().Add(advance)); e != nil || !ok {
			t.Fatal(e)
		}
		if advance == time.Hour && r.CallTest(ctx, c, pbx) == nil {
			t.Fatal("early dial")
		}
	}
	if err := r.CallTest(ctx, c, pbx); err != nil {
		t.Fatal(err)
	}
	if r.CallTest(ctx, c, pbx) == nil {
		t.Fatal("duplicate dial")
	}
}
