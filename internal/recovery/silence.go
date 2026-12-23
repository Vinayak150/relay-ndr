package recovery

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"relay/internal/chat"
	"time"
)

// SilenceOne uses the case row as a durable ownership fence. A duplicate
// worker cannot produce a second reminder. No external message is sent here.
func (r Runner) SilenceOne(ctx context.Context, tenant string, now time.Time) (bool, error) {
	if tenant == "" {
		return false, ErrConflict
	}
	tx, e := r.DB.Begin(ctx)
	if e != nil {
		return false, e
	}
	defer tx.Rollback(ctx)
	var ndr string
	var v int64
	var s chat.Session
	e = tx.QueryRow(ctx, `SELECT ndr,version,snapshot FROM relay_sessions
 WHERE tenant=$1 AND outreach_due<=$2 ORDER BY outreach_due,ndr LIMIT 1 FOR UPDATE SKIP LOCKED`, tenant, now).Scan(&ndr, &v, &s)
	if errors.Is(e, pgx.ErrNoRows) {
		return false, nil
	}
	if e != nil {
		return false, e
	}
	reply := s.Silence()
	var due *time.Time
	if reply.Kind == "remind" {
		next := now.Add(60 * time.Minute)
		due = &next
	}
	if reply.Kind != "" {
		v++
		if _, e = tx.Exec(ctx, `INSERT INTO relay_notices(tenant,ndr,version,kind,body) VALUES($1,$2,$3,$4,$5)`, tenant, ndr, v, reply.Kind, reply.Text); e != nil {
			return false, e
		}
	}
	if _, e = tx.Exec(ctx, `UPDATE relay_sessions SET version=$3,snapshot=$4,outreach_due=$5 WHERE tenant=$1 AND ndr=$2`, tenant, ndr, v, s, due); e != nil {
		return false, e
	}
	return true, tx.Commit(ctx)
}
