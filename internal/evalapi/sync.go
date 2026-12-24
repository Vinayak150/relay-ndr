package evalapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"relay/internal/recovery"
)

// Serialize sensitive replies with STOP and handoff in other processes.
// Acquire only after carrier I/O and release immediately after writing JSON.
func (s *server) guardReply(ctx context.Context, c recovery.Case, version int64, human bool) (pgx.Tx, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	var ok bool
	err = tx.QueryRow(ctx, `SELECT true FROM relay_sessions
 WHERE tenant=$1 AND ndr=$2 AND awb=$3 AND version=$4
 AND NOT (snapshot->>'OptedOut')::boolean AND (snapshot->>'Taken')::boolean=$5
 FOR SHARE`, c.Tenant, c.NDR, c.AWB, version, human).Scan(&ok)
	if err != nil {
		tx.Rollback(ctx)
		return nil, err
	}
	return tx, nil
}

// Sync is optional. The original evaluator request and response shapes stay intact.
// Only a current operator turn can be shown. A correction, STOP or release
// invalidates any unread response. Client cursors make polling replayable.
func (s *server) syncDesk(w http.ResponseWriter, r *http.Request) {
	var in struct{ After int64 }
	if !decode(w, r, &in) || in.After < 0 {
		w.WriteHeader(400)
		return
	}
	id := r.PathValue("id")
	s.mu.Lock()
	s.expire(time.Now())
	conv := s.sessions[id]
	if conv == nil || conv.opening || conv.active != 0 {
		s.mu.Unlock()
		w.WriteHeader(409)
		return
	}
	c := conv.c
	s.mu.Unlock()
	var v int64
	var human, suppressed, pending bool
	var msg, kind string
	err := s.db.QueryRow(r.Context(), `SELECT s.version,(snapshot->>'Taken')::boolean,(snapshot->>'OptedOut')::boolean,
 coalesce(snapshot->'Pending'<>'null'::jsonb,false),coalesce(d.body,n.body,''),coalesce(n.kind,'')
 FROM relay_sessions s LEFT JOIN relay_dialogue d ON d.tenant=s.tenant AND d.ndr=s.ndr AND d.version=s.version AND d.role='operator'
 LEFT JOIN relay_notices n ON n.tenant=s.tenant AND n.ndr=s.ndr AND n.version=s.version
 WHERE s.tenant=$1 AND s.ndr=$2 AND s.awb=$3`, c.Tenant, c.NDR, c.AWB).Scan(&v, &human, &suppressed, &pending, &msg, &kind)
	deliver := (human || kind == "remind") && !suppressed && msg != "" && v > in.After
	if err == nil && deliver {
		guard, e := s.guardReply(r.Context(), c, v, human)
		if e != nil {
			w.WriteHeader(409)
			return
		}
		defer guard.Rollback(r.Context())
	}
	s.mu.Lock()
	if err != nil || s.sessions[id] != conv || conv.opening || conv.active != 0 || !time.Now().Before(conv.until) || v < conv.version || in.After > v {
		s.mu.Unlock()
		w.WriteHeader(409)
		return
	}
	// Never advance a handle past a proposal the customer hasn't seen.
	conv.until = time.Now().Add(idleTTL)
	conv.key.until = conv.until
	if !pending {
		conv.version = v
		w.Header().Set(versionHeader, strconv.FormatInt(v, 10))
	}
	s.mu.Unlock()
	msgs := []map[string]string{}
	if deliver {
		msgs = append(msgs, map[string]string{"text": msg})
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"version": v, "messages": msgs, "human": human, "suppressed": suppressed})
}
