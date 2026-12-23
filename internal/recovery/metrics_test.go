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
	if e != nil || m.Opened != 1 || m.Responded != 1 || m.VerifiedRecovery != 1 || m.RecoveryProxy == nil || *m.RecoveryProxy != 1 || m.Delivered != nil || m.CostPerRescue != nil {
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
	if e != nil || m.CostPerRescue == nil || *m.CostPerRescue != 8.50 {
		t.Fatal(m, e)
	}
	if _, e = r.Open(ctx, Case{c.Tenant, "new", "other"}, Opening{}); e != nil {
		t.Fatal(e)
	}
	m, e = r.Metrics(ctx, c.Tenant)
	if e != nil || m.CostPerRescue != nil {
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
