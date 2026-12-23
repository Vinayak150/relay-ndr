package tms

import (
	"context"
	"encoding/json"
	"reflect"
)

// Evidence describes a particular operation, not the eventual delivery.
type Evidence int

const (
	Unknown Evidence = iota
	Applied
	Conflict
)

// EvidenceFor checks explicit receipts first. On the unkeyed sandbox,
// current state and timeline must independently agree on the effect.
func EvidenceFor(data []byte, awb, ndr, action, key string, payload []byte) Evidence {
	var shipment struct {
		AWB      string
		Timeline []struct {
			Event   string
			Key     string `json:"idempotency_key"`
			NDR     string `json:"ndr_id"`
			Action  string
			Status  string
			Payload map[string]string
		}
	}
	if key == "" || awb == "" || ndr == "" || json.Unmarshal(data, &shipment) != nil || shipment.AWB == "" {
		return Unknown
	}
	if shipment.AWB != awb {
		return Conflict
	}
	var wanted map[string]string
	if json.Unmarshal(payload, &wanted) != nil || wanted == nil {
		return Unknown
	}
	found := false
	for _, e := range shipment.Timeline {
		// An earlier booking cannot verify recovery of a later failure.
		if found && e.Event == "DELIVERY_FAILED" {
			return Conflict
		}
		if e.Key != key {
			continue
		}
		if found || e.Action != action || e.NDR != ndr || e.Status != "applied" || !reflect.DeepEqual(e.Payload, wanted) {
			return Conflict
		}
		found = true
	}
	if found {
		return Applied
	}
	state, _ := StateEvidence(data, awb, ndr, action, key, payload)
	return state
}

func (c *Client) Reconcile(ctx context.Context, token, awb, ndr, action, key string, payload []byte) (Evidence, error) {
	data, err := c.Shipment(ctx, token, awb)
	if err != nil {
		return Unknown, err
	}
	return EvidenceFor(data, awb, ndr, action, key, payload), nil
}
