package recovery

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"os"
	"relay/internal/chat"
	"time"
)

// A separate local key enables short-lived message bodies. Without it,
// retain only the workflow category. Never put the raw turn in the summary.
func historyCipher() (cipher.AEAD, error) {
	key, e := base64.StdEncoding.DecodeString(os.Getenv("RELAY_HISTORY_KEY"))
	if e != nil || len(key) != 32 {
		return nil, ErrConflict
	}
	block, e := aes.NewCipher(key)
	if e != nil {
		return nil, e
	}
	return cipher.NewGCMWithRandomNonce(block)
}
func binding(c Case, v int64, role string) []byte {
	b, _ := json.Marshal([]any{c, v, role})
	return b
}
func recordTurn(ctx context.Context, tx pgx.Tx, c Case, v int64, s chat.Session, r chat.Reply, text string) error {
	summary := "Customer message"
	if s.Pending != nil {
		summary = "Request · " + s.Pending.Action
	}
	if s.OptedOut {
		summary = "Contact suppressed"
	}
	var sealed []byte
	if os.Getenv("RELAY_HISTORY_KEY") != "" && !s.OptedOut {
		a, e := historyCipher()
		if e != nil {
			return e
		}
		sealed = a.Seal(nil, nil, []byte(text), binding(c, v, "customer"))
	}
	if _, e := tx.Exec(ctx, `INSERT INTO relay_dialogue(tenant,ndr,version,role,body,sealed) VALUES($1,$2,$3,'customer',$4,$5)`, c.Tenant, c.NDR, v, summary, sealed); e != nil {
		return e
	}
	if r.Kind != "" {
		_, e := tx.Exec(ctx, `INSERT INTO relay_dialogue(tenant,ndr,version,role,body) VALUES($1,$2,$3,'assistant',$4)`, c.Tenant, c.NDR, v, "Workflow · "+r.Kind)
		return e
	}
	return nil
}

func (r Runner) OperatorReply(ctx context.Context, c Case, seen int64, actor, action string) error {
	v, s, e := r.load(ctx, c)
	if e != nil {
		return e
	}
	if seen != v {
		return ErrStale
	}
	text := s.OperatorText(action)
	if !s.Taken || s.OptedOut || text == "" || !operatorPattern.MatchString(actor) {
		return ErrConflict
	}
	tag, e := r.DB.Exec(ctx, `WITH changed AS (
 UPDATE relay_sessions SET version=version+1 WHERE tenant=$1 AND ndr=$2 AND awb=$3 AND version=$4 AND operator_id=$5 RETURNING tenant,ndr,version)
 INSERT INTO relay_dialogue(tenant,ndr,version,role,body)
 SELECT tenant,ndr,version,'operator',$6 FROM changed`, c.Tenant, c.NDR, c.AWB, v, actor, text)
	if e != nil {
		return e
	}
	if tag.RowsAffected() != 1 {
		return ErrStale
	}
	return nil
}

type Event struct {
	At      time.Time `json:"at"`
	Version int64     `json:"version"`
	Role    string    `json:"role"`
	Text    string    `json:"text"`
}

func (r Runner) Transcript(ctx context.Context, c Case, actor string) (int64, []Event, error) {
	var v int64
	var owner string
	e := r.DB.QueryRow(ctx, "SELECT version,operator_id FROM relay_sessions WHERE tenant=$1 AND ndr=$2 AND awb=$3", c.Tenant, c.NDR, c.AWB).Scan(&v, &owner)
	if e != nil {
		return 0, nil, e
	}
	rows, e := r.DB.Query(ctx, `WITH shipment AS (
 SELECT tenant,ndr,version,attempted_at,opened_at FROM relay_sessions WHERE tenant=$1 AND ndr=$2 AND awb=$4 AND version=$3
), ops AS (
 SELECT o.id,o.action,coalesce(t.version,s.version) AS version
 FROM shipment s JOIN relay_operations o USING(tenant,ndr)
 LEFT JOIN relay_turns t ON t.tenant=s.tenant AND t.ndr=s.ndr AND t.operation=o.id
 WHERE o.awb=$4
), history AS (
 SELECT version,role,body,sealed,created_at,0::bigint AS seq FROM relay_dialogue WHERE tenant=$1 AND ndr=$2 AND version<=$3
 UNION ALL SELECT 0,'carrier','Delivery attempt failed',NULL,attempted_at,0 FROM shipment WHERE attempted_at IS NOT NULL
 UNION ALL SELECT 0,'control','Recovery case opened',NULL,opened_at,0 FROM shipment
 UNION ALL SELECT version,'control',CASE WHEN claimed THEN 'Operator joined' ELSE 'Control released' END,NULL,occurred,0 FROM relay_handoffs WHERE tenant=$1 AND ndr=$2 AND version<=$3
 UNION ALL SELECT version,'control',CASE WHEN kind='remind' THEN body ELSE 'No reply · assigned to support' END,NULL,created_at,0 FROM relay_notices WHERE tenant=$1 AND ndr=$2 AND version<=$3
 UNION ALL SELECT o.version,'dispatch',o.action||' · '||e.state||' · attempt '||e.attempt,NULL,e.occurred,e.seq
 FROM ops o JOIN relay_events e ON e.operation=o.id
 UNION ALL SELECT o.version,'verification',o.action||' · '||c.outcome,NULL,c.checked_at,c.seq
 FROM ops o JOIN relay_checks c ON c.operation=o.id
 UNION ALL SELECT s.version,'voice','Voice reservation · current status '||v.state,NULL,v.created_at,0
 FROM shipment s JOIN relay_voice v USING(tenant,ndr)
)
SELECT version,role,body,sealed,created_at FROM history
ORDER BY created_at,version,CASE role WHEN 'control' THEN 0 WHEN 'customer' THEN 1 WHEN 'assistant' THEN 2 WHEN 'dispatch' THEN 3 ELSE 4 END,seq`, c.Tenant, c.NDR, v, c.AWB)
	if e != nil {
		return 0, nil, e
	}
	defer rows.Close()
	events := []Event{}
	a, _ := historyCipher()
	for rows.Next() {
		var x Event
		var b []byte
		var at time.Time
		if e = rows.Scan(&x.Version, &x.Role, &x.Text, &b, &at); e != nil {
			return 0, nil, e
		}
		if actor != "" && owner == actor && a != nil && len(b) > 0 && time.Since(at) < 24*time.Hour {
			if raw, err := a.Open(nil, nil, b, binding(c, x.Version, x.Role)); err == nil {
				x.Text = string(raw)
			}
		}
		x.At = at.UTC()
		events = append(events, x)
	}
	if e = rows.Err(); e != nil {
		return 0, nil, e
	}
	rows.Close()
	var current int64
	if e = r.DB.QueryRow(ctx, "SELECT version FROM relay_sessions WHERE tenant=$1 AND ndr=$2 AND awb=$3", c.Tenant, c.NDR, c.AWB).Scan(&current); e != nil || current != v {
		return 0, nil, ErrStale
	}
	return v, events, nil
}
