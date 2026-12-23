package recovery

import (
	"context"
	"relay/internal/chat"
)

type VoiceCaller interface {
	PlaceTest(context.Context, string) (string, error)
}

// CallTest reserves once under the case lock, and never repeats even after an
// uncertain network outcome. A reservation is the start boundary. A later
// STOP cannot undo an already started call. No customer phone numbers used.
func (r Runner) CallTest(ctx context.Context, c Case, caller VoiceCaller) error {
	tx, e := r.DB.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	var s chat.Session
	var v int64
	if e = tx.QueryRow(ctx, `SELECT snapshot,version FROM relay_sessions WHERE tenant=$1 AND ndr=$2 AND awb=$3 AND operator_id='' AND EXISTS (SELECT 1 FROM relay_notices n WHERE n.tenant=$1 AND n.ndr=$2 AND n.kind='handoff' AND n.version=relay_sessions.version) FOR UPDATE`, c.Tenant, c.NDR, c.AWB).Scan(&s, &v); e != nil {
		return e
	}
	if s.OptedOut || s.Closed || s.Responded || !s.Reminded || !s.Taken {
		return ErrConflict
	}
	tag, e := tx.Exec(ctx, `INSERT INTO relay_voice(tenant,ndr,state) VALUES($1,$2,'reserved') ON CONFLICT DO NOTHING`, c.Tenant, c.NDR)
	if e != nil {
		return e
	}
	if tag.RowsAffected() != 1 {
		return ErrConflict
	}
	if e = tx.Commit(ctx); e != nil {
		return e
	}
	// Check again immediately before provider invocation.
	current, latest, e := r.load(ctx, c)
	if e != nil || current != v || !latest.Taken || latest.Closed || latest.OptedOut || latest.Responded {
		return ErrConflict
	}
	_, callErr := caller.PlaceTest(ctx, s.Language)
	state := "provider_accepted"
	if callErr != nil {
		state = "uncertain"
	}
	if _, e = r.DB.Exec(ctx, `UPDATE relay_voice SET state=$3 WHERE tenant=$1 AND ndr=$2`, c.Tenant, c.NDR, state); e != nil {
		return e
	}
	return callErr
}
