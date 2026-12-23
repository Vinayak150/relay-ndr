package main

import (
	"context"
	"fmt"
	"relay/internal/recovery"
	"time"
)

// Synthetic scenarios exercise the same store as the live queue. No TMS client.
func seed(ctx context.Context, r recovery.Runner, tenant string) error {
	now := time.Date(2026, 12, 23, 5, 0, 0, 0, time.UTC)
	for i, x := range []struct{ lang, text string }{{"en", "pay online"}, {"hinglish", "kal shaam"}, {"hi", "कल शाम"}, {"ta", "STOP"}, {"en", "tomorrow morning"}} {
		id := fmt.Sprintf("demo-%d", i)
		c := recovery.Case{Tenant: tenant, NDR: id, AWB: id}
		if _, e := r.Open(ctx, c, recovery.Opening{Language: x.lang}); e != nil {
			return e
		}
		if _, e := r.Apply(ctx, c, "first", 0, x.text, now, nil); e != nil {
			return e
		}
		if i == 0 || i == 4 {
			a, e := r.Apply(ctx, c, "yes", 1, "yes", now, nil)
			if e != nil {
				return e
			}
			if i == 0 {
				if e = r.Handoff(ctx, c, 2, "demo", true); e != nil {
					return e
				}
			} else {
				if _, e = r.DB.Exec(ctx, "UPDATE relay_operations SET state='accepted',attempts=1 WHERE id=$1", a.Operation); e != nil {
					return e
				}
				if _, e = r.DB.Exec(ctx, "INSERT INTO relay_checks(operation,outcome) VALUES($1,'applied')", a.Operation); e != nil {
					return e
				}
			}
		}
	}
	return nil
}
