package recovery

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// TenantID scopes a sandbox to its bearer key without storing the key in the queue.
func TenantID(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// DrainOne selects the oldest due operation for this key. Deliver owns the
// atomic lease, including when a foreground request races a background retry.
// A persisted outcome (including rejection) is not a worker infrastructure error.
func (r Runner) DrainOne(ctx context.Context, token string) (string, error) {
	return r.drainDue(ctx, token, 0)
}

func (r Runner) drainDue(ctx context.Context, token string, grace int) (string, error) {
	if token == "" {
		return "", errors.New("missing TMS credential")
	}
	tenant := TenantID(token)
	var id string
	err := r.DB.QueryRow(ctx, `SELECT id::text FROM relay_operations
 WHERE tenant=$1 AND state IN ('pending','sending','uncertain') AND due<=now()
 AND (state='sending' OR due<=now()-$2*interval '1 second')
 ORDER BY due, relay_operations.id LIMIT 1`, tenant, grace).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	state, err := r.Deliver(ctx, tenant, id, token)
	if errors.Is(err, ErrBusy) {
		return "", nil
	}
	if state != "" {
		return state, nil
	}
	return "", err
}

// Run drains on startup and waits when idle. Only sanitized state names
// reach the reporter. Never bypass the shared TMS client's rate gate.
func (r Runner) Run(ctx context.Context, token string, report func(string)) error {
	if token == "" {
		return errors.New("missing TMS credential")
	}
	for ctx.Err() == nil {
		state, err := r.DrainOne(ctx, token)
		if ctx.Err() != nil {
			break
		}
		delay := time.Second
		if err != nil {
			report("database unavailable")
			delay = 5 * time.Second
		} else if state != "" {
			report(state)
			continue
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
	}
	return ctx.Err()
}
