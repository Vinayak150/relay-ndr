package recovery

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
)

type pagesFunc func(func(json.RawMessage) error) error

func (f pagesFunc) Pages(_ context.Context, _, _ string, visit func(json.RawMessage) error) error {
	return f(visit)
}
func TestReconcileFeed(t *testing.T) {
	r, c, key := setupCase(t)
	ctx := t.Context()
	feed := pagesFunc(func(visit func(json.RawMessage) error) error {
		if e := visit(json.RawMessage(fmt.Sprintf(`{"items":[{"ndr_id":%q,"awb":%q}],"next_page":2}`, c.NDR, c.AWB))); e != nil {
			return e
		}
		return visit(json.RawMessage(`{"events":[{"ndr_id":"missing-webhook","awb":"S2","reason_code":"COD_NOT_READY","brand":"test","customer":{"preferred_language":"ta"},"address":{"city":"test"},"attempted_at":"2026-12-23T05:00:00Z"}],"next_page":null}`))
	})
	if n, e := r.PollOpen(ctx, key, feed); e != nil || n != 1 {
		t.Fatal(n, e)
	}
	if n, e := r.PollOpen(ctx, key, feed); e != nil || n != 0 {
		t.Fatal(n, e)
	}
	item := Case{Tenant: c.Tenant, NDR: "missing-webhook", AWB: "S2"}
	_, s, e := r.load(ctx, item)
	if e != nil || s.Language != "ta" || s.Reason != "COD_NOT_READY" {
		t.Fatal(e, s.Language, s.Reason)
	}
	_, history, err := r.Transcript(ctx, item, "")
	if err != nil || len(history) != 3 || history[2].Role != "assistant" || history[2].Version != 0 || history[2].Text == "" || history[2].Text != s.Open().Text {
		t.Fatal("expected one localized opening after two scans", err)
	}
}

func TestScanRejectsChangedBinding(t *testing.T) {
	r, c, key := setupCase(t)
	_, e := r.PollOpen(t.Context(), key, pagesFunc(func(visit func(json.RawMessage) error) error {
		return visit(json.RawMessage(fmt.Sprintf(`{"data":[{"ndr_id":%q,"awb":"mismatch"}]}`, c.NDR)))
	}))
	if e != ErrConflict {
		t.Fatal(e)
	}
}
