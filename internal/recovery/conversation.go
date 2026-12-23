package recovery

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"relay/internal/chat"
)

var ErrStale = errors.New("conversation advanced; refresh before replying")

// Case comes from trusted NDR data. Event IDs are stable opaque transport IDs.
// Version identifies the conversation the sender saw, not the latest proposal.
type Case struct{ Tenant, NDR, AWB string }
type Opening struct{ Language, Reason, City string }
type TurnResult struct {
	Language  string
	Version   int64
	Reply     chat.Reply
	Operation string
	Duplicate bool
}

func (r Runner) Open(ctx context.Context, c Case, o Opening) (TurnResult, error) {
	if c.Tenant == "" || c.NDR == "" || c.AWB == "" {
		return TurnResult{}, ErrConflict
	}
	s := chat.Session{Language: o.Language, Reason: o.Reason, City: o.City}
	data, err := json.Marshal(s)
	if err != nil {
		return TurnResult{}, err
	}
	tag, err := r.DB.Exec(ctx, `INSERT INTO relay_sessions(tenant,ndr,awb,snapshot) VALUES($1,$2,$3,$4)
 ON CONFLICT(tenant,ndr) DO NOTHING`, c.Tenant, c.NDR, c.AWB, data)
	if err != nil {
		return TurnResult{}, err
	}
	if tag.RowsAffected() == 1 {
		return TurnResult{Reply: s.Open()}, nil
	}
	v, _, err := r.load(ctx, c)
	return TurnResult{Version: v, Duplicate: true}, err
}

func (r Runner) load(ctx context.Context, c Case) (int64, chat.Session, error) {
	var v int64
	var s chat.Session
	err := r.DB.QueryRow(ctx, `SELECT version,snapshot FROM relay_sessions WHERE tenant=$1 AND ndr=$2 AND awb=$3`, c.Tenant, c.NDR, c.AWB).Scan(&v, &s)
	return v, s, err
}

// Apply evaluates outside the transaction so a PIN lookup never holds a row lock.
// A lost acknowledgement can be retried with the original event ID. Replays
// return the durable operation ID without sending a second customer message.
func (r Runner) Apply(ctx context.Context, c Case, event string, seen int64, text string, now time.Time, check chat.PinCheck) (TurnResult, error) {
	if event == "" || seen < 0 {
		return TurnResult{}, ErrConflict
	}
	for {
		v, s, err := r.load(ctx, c)
		if err != nil {
			return TurnResult{}, err
		}
		var old TurnResult
		err = r.DB.QueryRow(ctx, `SELECT version,coalesce(operation::text,'') FROM relay_turns WHERE tenant=$1 AND ndr=$2 AND event_id=$3`, c.Tenant, c.NDR, event).Scan(&old.Version, &old.Operation)
		if err == nil {
			old.Duplicate = true
			return old, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return TurnResult{}, err
		}
		if seen != v {
			// STOP does not depend on which proposal the customer saw.
			var probe chat.Session
			probe.Turn(text, now, nil)
			if !probe.OptedOut {
				return TurnResult{}, ErrStale
			}
		}
		reply := s.Turn(text, now, check)
		result, err := r.saveTurn(ctx, c, event, v, s, reply, text)
		if errors.Is(err, ErrStale) {
			continue
		}
		return result, err
	}
}

func (r Runner) saveTurn(ctx context.Context, c Case, event string, v int64, s chat.Session, reply chat.Reply, text string) (TurnResult, error) {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return TurnResult{}, err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `UPDATE relay_sessions SET version=version+1,snapshot=$5
 WHERE tenant=$1 AND ndr=$2 AND awb=$3 AND version=$4`, c.Tenant, c.NDR, c.AWB, v, s)
	if err != nil {
		return TurnResult{}, err
	}
	if tag.RowsAffected() != 1 {
		return TurnResult{}, ErrStale
	}
	var id string
	if d := reply.Decision; d != nil {
		data, e := json.Marshal(d.Fields)
		if e != nil {
			return TurnResult{}, e
		}
		id, err = enqueue(ctx, tx, Decision{c.Tenant, c.NDR, c.AWB, d.Action, int64(d.Revision), data})
		if err != nil {
			return TurnResult{}, err
		}
		reply.Decision = nil // only the persisted operation may be dispatched
	}
	_, err = tx.Exec(ctx, `INSERT INTO relay_turns(tenant,ndr,event_id,version,operation) VALUES($1,$2,$3,$4,NULLIF($5,'')::uuid)`, c.Tenant, c.NDR, event, v+1, id)
	if err != nil {
		return TurnResult{}, err
	}
	if err = recordTurn(ctx, tx, c, v+1, s, reply, text); err != nil {
		return TurnResult{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return TurnResult{}, err
	}
	return TurnResult{Version: v + 1, Language: s.Language, Reply: reply, Operation: id}, nil
}

// OperatorInboxTurn accepts a customer message on a handle that predates
// takeover only while a human controls the case. Never replay it into automation.
// The exact version passed to Apply fences any intervening release.
func (r Runner) OperatorInboxTurn(ctx context.Context, c Case, event, text string, now time.Time) (TurnResult, error) {
	v, s, e := r.load(ctx, c)
	if e != nil {
		return TurnResult{}, e
	}
	if !s.Taken || s.OptedOut {
		return TurnResult{}, ErrStale
	}
	return r.Apply(ctx, c, event, v, text, now, nil)
}
