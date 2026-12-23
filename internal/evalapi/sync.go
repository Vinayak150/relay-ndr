package evalapi

import (
	"encoding/json"
	"net/http"
	"time"
)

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
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil || s.sessions[id] != conv || conv.opening || conv.active != 0 || !time.Now().Before(conv.until) || v < conv.version || in.After > v {
		w.WriteHeader(409)
		return
	}
	// Never advance a handle past a proposal the customer hasn't seen.
	conv.until = time.Now().Add(idleTTL)
	conv.key.until = conv.until
	if !pending {
		conv.version = v
	}
	msgs := []map[string]string{}
	if (human || kind == "remind") && !suppressed && msg != "" && v > in.After {
		msgs = append(msgs, map[string]string{"text": msg})
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"version": v, "messages": msgs, "human": human, "suppressed": suppressed})
}
