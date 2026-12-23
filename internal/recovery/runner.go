// Package recovery persists one operation per confirmed shipment decision.
package recovery

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"math"
	"relay/internal/tms"
	"time"
)

//go:embed schema.sql
var Schema string

type Decision struct {
	Tenant, NDR, AWB, Action string
	Revision                 int64
	Payload                  json.RawMessage
}
type Writer interface {
	Write(context.Context, string, string, string, string, []byte) error
}
type Runner struct {
	DB  *pgxpool.Pool
	TMS Writer
}

var ErrConflict = errors.New("confirmed revision has different contents")
var ErrBusy = errors.New("operation in flight or awaiting retry")

// Enqueue accepts only validated and confirmed decisions from the policy layer.
// The generated UUID survives process restarts and every attempt uses the saved bytes.
func (r Runner) Enqueue(ctx context.Context, d Decision) (string, error) {
	return enqueue(ctx, r.DB, d)
}

type queryRower interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func enqueue(ctx context.Context, db queryRower, d Decision) (string, error) {
	if d.Tenant == "" || d.NDR == "" || d.AWB == "" || !json.Valid(d.Payload) {
		return "", errors.New("invalid decision")
	}
	var id string
	err := db.QueryRow(ctx, `INSERT INTO relay_operations AS o(tenant,ndr,awb,revision,action,payload)
 VALUES($1,$2,$3,$4,$5,$6)
 ON CONFLICT(tenant,ndr,revision) DO UPDATE SET revision=o.revision
 WHERE o.awb=excluded.awb AND o.action=excluded.action AND o.payload=excluded.payload
 RETURNING id::text`, d.Tenant, d.NDR, d.AWB, d.Revision, d.Action, []byte(d.Payload)).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrConflict
	}
	return id, err
}

// Deliver leases a single attempt without holding database locks across HTTP.
// A stale worker cannot overwrite a newer attempt's result.
func (r Runner) Deliver(ctx context.Context, tenant, id, token string) (string, error) {
	if token == "" || tenant != TenantID(token) {
		return "", errors.New("credential does not match tenant")
	}
	if _, err := r.DB.Exec(ctx, "UPDATE relay_operations SET state='review',held=true WHERE tenant=$1 AND id=$2 AND state='sending' AND (held OR attempts>=4) AND due<=now()", tenant, id); err != nil {
		return "", err
	}
	var awb, action, ndr string
	var payload []byte
	var attempt int
	err := r.DB.QueryRow(ctx, `UPDATE relay_operations SET state='sending',attempts=attempts+1,due=now()+interval '45 seconds'
 WHERE tenant=$1 AND id=$2 AND state IN ('pending','uncertain','sending') AND due<=now() AND NOT held AND attempts<4
 RETURNING awb,action,payload,attempts,ndr`, tenant, id).Scan(&awb, &action, &payload, &attempt, &ndr)
	if errors.Is(err, pgx.ErrNoRows) {
		var state string
		err = r.DB.QueryRow(ctx, "SELECT state FROM relay_operations WHERE tenant=$1 AND id=$2", tenant, id).Scan(&state)
		if err != nil {
			return "", err
		}
		switch state {
		case "accepted", "rejected", "review":
			return state, nil
		}
		return state, ErrBusy
	}
	if err != nil {
		return "", err
	}
	request, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	var writeErr error
	evidence := tms.Unknown
	if reader, ok := r.TMS.(interface {
		Reconcile(context.Context, string, string, string, string, string, []byte) (tms.Evidence, error)
	}); ok && attempt > 1 {
		evidence, writeErr = reader.Reconcile(request, token, awb, ndr, action, id, payload)
	}
	if writeErr == nil && evidence == tms.Unknown {
		// Reconciliation may have blocked while an operator took control.
		var allowed bool
		err = r.DB.QueryRow(request, `SELECT NOT held AND state='sending' AND attempts=$2 AND due>now()
 FROM relay_operations WHERE id=$1`, id, attempt).Scan(&allowed)
		switch {
		case err != nil:
			writeErr = err
		case !allowed:
			writeErr = ErrBusy
		default:
			writeErr = r.TMS.Write(request, token, awb, action, id, payload)
		}
	}
	state := "accepted"
	delay := 1 << attempt
	if writeErr != nil {
		state = "uncertain"
		var limited *tms.RateLimitError
		if errors.As(writeErr, &limited) {
			delay = max(delay, int(math.Ceil(limited.RetryAfter.Seconds())))
		}
		if errors.Is(writeErr, tms.ErrRejected) && attempt == 1 {
			state = "rejected"
		} else if attempt >= 4 || errors.Is(writeErr, tms.ErrRejected) {
			state = "review"
		}
	}
	if evidence == tms.Conflict {
		state = "review"
		writeErr = ErrConflict
	}
	// On exhausted ambiguous attempts, block all further writes but allow
	// bounded read-only receipt checks. Never promote a known conflict or rejection.
	readOnly := state == "review" && evidence != tms.Conflict && !errors.Is(writeErr, tms.ErrRejected)
	err = r.DB.QueryRow(ctx, `WITH finished AS (UPDATE relay_operations SET
 held=held OR $6,
 state=CASE WHEN held AND $4::text='uncertain' THEN 'review' ELSE $4 END,due=now()+$5*interval '1 second'
 WHERE tenant=$1 AND id=$2 AND attempts=$3 AND state='sending' RETURNING id,state),
 conflicts AS (INSERT INTO relay_checks(operation,outcome)
 SELECT id,'conflict' FROM finished WHERE $7)
 SELECT state FROM finished`, tenant, id, attempt, state, delay, readOnly, evidence == tms.Conflict).Scan(&state)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrBusy
	}
	if err != nil {
		return "", fmt.Errorf("persist result: %w", err)
	}
	return state, writeErr
}
