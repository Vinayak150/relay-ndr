package recovery

import (
	"context"
	"regexp"
	"relay/internal/chat"
)

var operatorPattern = regexp.MustCompile("^[A-Za-z0-9_-]{1,48}$")

// Handoff serializes ownership with customer turns. A leased operation may
// already have reached the carrier. Preserve its result and forbid retries.
func (r Runner) Handoff(ctx context.Context, c Case, seen int64, actor string, claim bool) error {
	if !operatorPattern.MatchString(actor) {
		return ErrConflict
	}
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var v int64
	var s chat.Session
	var owner string
	err = tx.QueryRow(ctx, `SELECT version,snapshot,operator_id FROM relay_sessions
 WHERE tenant=$1 AND ndr=$2 AND awb=$3 FOR UPDATE`, c.Tenant, c.NDR, c.AWB).Scan(&v, &s, &owner)
	if err != nil {
		return err
	}
	if v != seen {
		return ErrStale
	}
	if claim {
		if owner != "" || s.OptedOut {
			return ErrConflict
		}
		owner = actor
		s.Takeover()
		_, err = tx.Exec(ctx, `UPDATE relay_operations SET held=true,
 state=CASE WHEN state='sending' THEN state ELSE 'review' END
 WHERE tenant=$1 AND ndr=$2 AND awb=$3 AND action<>'opt-out'
 AND state IN ('pending','uncertain','sending')`, c.Tenant, c.NDR, c.AWB)
		if err != nil {
			return err
		}
	} else {
		if owner != actor {
			return ErrConflict
		}
		owner = ""
		s.Taken = false
	}
	_, err = tx.Exec(ctx, `UPDATE relay_sessions SET operator_id=$3,snapshot=$4,version=version+1,outreach_due=NULL
 WHERE tenant=$1 AND ndr=$2`, c.Tenant, c.NDR, owner, s)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO relay_handoffs(tenant,ndr,version,operator_id,claimed)
 VALUES($1,$2,$3,$4,$5)`, c.Tenant, c.NDR, v+1, actor, claim)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// CanReply checks the persisted version again after slow carrier requests.
func (r Runner) CanReply(ctx context.Context, c Case, version int64) bool {
	v, s, err := r.load(ctx, c)
	return err == nil && v == version && !s.Taken && !s.OptedOut
}
