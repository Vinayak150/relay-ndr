package recovery

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// RecoverTenant shares the foreground client's rate limiter. A new session
// supplies the credential after restart. Do not persist the token.
func (r Runner) RecoverTenant(ctx context.Context, token string) error {
	if token == "" {
		return ErrConflict
	}
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			// A transient failure leaves the durable job eligible for a later tick.
			// Try both queues so a busy write queue cannot starve late receipts.
			_, _ = r.drainDue(ctx, token, 30)
			_, _ = r.checkLate(ctx, token)
			for range 100 {
				if done, err := r.SilenceOne(ctx, TenantID(token), time.Now()); err != nil || !done {
					break
				}
			}
		}
	}
}

// A lease prevents duplicate timeline polls across workers. Accepted operations
// are read-only here. Four inconclusive observations exhaust the poll budget.
func (r Runner) checkLate(ctx context.Context, token string) (bool, error) {
	if token == "" {
		return false, ErrConflict
	}
	c := Case{Tenant: TenantID(token)}
	var id string
	err := r.DB.QueryRow(ctx, `WITH candidate AS (
 SELECT o.id FROM relay_operations o
 WHERE o.tenant=$1 AND (o.state='accepted' OR (o.state='review' AND o.held AND o.attempts>0)) AND o.due<=now()-interval '30 seconds'
 AND (SELECT count(*)<4 AND count(*) FILTER (WHERE outcome<>'unknown')=0
      FROM relay_checks WHERE operation=o.id)
 ORDER BY o.due,o.id LIMIT 1 FOR UPDATE SKIP LOCKED
 ) UPDATE relay_operations o SET due=now()+interval '45 seconds'
 FROM candidate WHERE o.id=candidate.id RETURNING o.id::text,o.ndr,o.awb`, c.Tenant).Scan(&id, &c.NDR, &c.AWB)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return r.Dispatch(ctx, c, id, token)
}
