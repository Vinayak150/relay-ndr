package recovery

import (
	"context"
	"relay/internal/tms"
)

// Dispatch attempts the durable operation and independently checks the receipt.
// An uncertain POST may already have taken effect. Never resend it here.
func (r Runner) Dispatch(ctx context.Context, c Case, id, token string) (bool, error) {
	if token == "" || TenantID(token) != c.Tenant {
		return false, ErrConflict
	}
	client, ok := r.TMS.(*tms.Client)
	if !ok {
		return false, ErrConflict
	}
	var action string
	var payload []byte
	err := r.DB.QueryRow(ctx, `SELECT action,payload FROM relay_operations WHERE tenant=$1 AND ndr=$2 AND awb=$3 AND id=$4`, c.Tenant, c.NDR, c.AWB, id).Scan(&action, &payload)
	if err != nil {
		return false, err
	}
	state, err := r.Deliver(ctx, c.Tenant, id, token)
	if state != "accepted" && state != "uncertain" || err == ErrBusy {
		return false, err
	}
	evidence, readErr := client.Reconcile(ctx, token, c.AWB, c.NDR, action, id, payload)
	outcome := map[tms.Evidence]string{tms.Unknown: "unknown", tms.Applied: "applied", tms.Conflict: "conflict"}[evidence]
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `INSERT INTO relay_checks(operation,outcome) VALUES($1,$2)`, id, outcome); err != nil {
		return false, err
	}
	if evidence != tms.Unknown {
		target := "accepted"
		if evidence == tms.Conflict {
			target = "review"
		}
		tag, e := tx.Exec(ctx, `UPDATE relay_operations SET state=$2 WHERE id=$1 AND state IN ('accepted','uncertain')`, id, target)
		if e != nil {
			return false, e
		}
		if tag.RowsAffected() != 1 {
			return false, ErrBusy
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return false, err
	}
	return evidence == tms.Applied, readErr
}
