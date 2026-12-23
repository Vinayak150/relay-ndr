package recovery

import (
	"testing"
)

func TestRecoveryMetricsTenant(t *testing.T) {
	r, c, _, id := confirmedCase(t)
	ctx := t.Context()
	if _, e := r.DB.Exec(ctx, "UPDATE relay_operations SET state='accepted' WHERE id=$1; ", id); e != nil {
		t.Fatal(e)
	}
	if _, e := r.DB.Exec(ctx, "INSERT INTO relay_checks(operation,outcome) VALUES($1,'applied')", id); e != nil {
		t.Fatal(e)
	}
	m, e := r.Metrics(ctx, c.Tenant)
	if e != nil || m.Contacted != 1 || m.Resolved != 1 || m.Unresolved != 0 || m.RescuedPercent != nil || m.Opened != 1 || m.Responded != 1 || m.VerifiedRecovery != 1 || m.RecoveryProxy == nil || *m.RecoveryProxy != 1 || m.Delivered != nil || m.CostPerRescue != nil {
		t.Fatal(m, e)
	}
	m, e = r.Metrics(ctx, "missing-tenant")
	if e != nil || m.Opened != 0 || m.RecoveryProxy != nil {
		t.Fatal(m, e)
	}
}

func TestCompleteCostCohort(t *testing.T) {
	r, c, _, id := confirmedCase(t)
	ctx := t.Context()
	if _, e := r.DB.Exec(ctx, "UPDATE relay_operations SET state='accepted' WHERE id=$1", id); e != nil {
		t.Fatal(e)
	}
	if _, e := r.DB.Exec(ctx, "INSERT INTO relay_checks(operation,outcome) VALUES($1,'applied')", id); e != nil {
		t.Fatal(e)
	}
	if _, e := r.DB.Exec(ctx, "INSERT INTO relay_economics(tenant,ndr,cost_paise,delivered) VALUES($1,$2,850,true)", c.Tenant, c.NDR); e != nil {
		t.Fatal(e)
	}
	m, e := r.Metrics(ctx, c.Tenant)
	if e != nil || m.RescuedPercent == nil || *m.RescuedPercent != 100 || m.CostPerRescue == nil || *m.CostPerRescue != 8.50 {
		t.Fatal(m, e)
	}
	if _, e = r.Open(ctx, Case{c.Tenant, "new", "other"}, Opening{}); e != nil {
		t.Fatal(e)
	}
	m, e = r.Metrics(ctx, c.Tenant)
	if e != nil || m.RescuedPercent != nil || m.CostPerRescue != nil {
		t.Fatal("partial cohort", e)
	}
}

func TestOpeningWindow(t *testing.T) {
	r, c, _ := setupCase(t)
	ctx := t.Context()
	for _, x := range []struct{ seconds, onTime, late, unknown int64 }{{1800, 1, 0, 0}, {1801, 0, 1, 0}, {-1, 0, 0, 1}} {
		if _, e := r.DB.Exec(ctx, "UPDATE relay_sessions SET attempted_at=opened_at-make_interval(secs=>$2) WHERE tenant=$1", c.Tenant, float64(x.seconds)); e != nil {
			t.Fatal(e)
		}
		m, e := r.Metrics(ctx, c.Tenant)
		if e != nil || m.OnTime != x.onTime || m.Late != x.late || m.UnknownTime != x.unknown {
			t.Fatal(m, e)
		}
	}
}

func TestReturnAndContactPreference(t *testing.T) {
	for _, action := range []string{"rto", "opt-out"} {
		r, c, _, id := confirmedCase(t)
		ctx := t.Context()
		if _, e := r.DB.Exec(ctx, "UPDATE relay_operations SET action=$2,state='accepted' WHERE id=$1", id, action); e != nil {
			t.Fatal(e)
		}
		if _, e := r.DB.Exec(ctx, "INSERT INTO relay_checks(operation,outcome) VALUES($1,'applied')", id); e != nil {
			t.Fatal(e)
		}
		m, e := r.Metrics(ctx, c.Tenant)
		if e != nil || m.VerifiedRecovery != 0 || (m.Resolved == 1) != (action == "rto") || (m.MedianResolutionSeconds != nil) != (action == "rto") {
			t.Fatal(m, e)
		}
		if _, e = r.DB.Exec(ctx, "INSERT INTO relay_checks(operation,outcome) VALUES($1,'conflict')", id); e != nil {
			t.Fatal(e)
		}
		m, e = r.Metrics(ctx, c.Tenant)
		if e != nil || m.Resolved != 0 || m.Unresolved != 1 {
			t.Fatal(m, e)
		}
	}
}
func TestChronologicalCarrierEvidence(t *testing.T) {
	r, c, _, id := confirmedCase(t)
	ctx := t.Context()
	for _, state := range []string{"sending", "uncertain", "accepted"} {
		if _, e := r.DB.Exec(ctx, "UPDATE relay_operations SET state=$2 WHERE id=$1", id, state); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := r.DB.Exec(ctx, "INSERT INTO relay_checks(operation,outcome) VALUES($1,'unknown'),($1,'applied')", id); e != nil {
		t.Fatal(e)
	}
	_, events, e := r.Transcript(ctx, c, "")
	if e != nil {
		t.Fatal(e)
	}
	dispatch, checks := 0, 0
	for i, x := range events {
		if x.At.IsZero() || i > 0 && x.At.Before(events[i-1].At) {
			t.Fatal("invalid timestamp order")
		}
		switch x.Role {
		case "dispatch":
			dispatch++
		case "verification":
			checks++
		}
	}
	if dispatch != 4 || checks != 2 {
		t.Fatal(dispatch, checks)
	}
	c.Tenant += "other"
	if _, _, e = r.Transcript(ctx, c, ""); e == nil {
		t.Fatal("tenant leak")
	}
}
