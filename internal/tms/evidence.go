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

// EvidenceFor accepts only explicit, matching operation receipts. The public
// docs don't specify timeline fields. A missing key is never proof of success.
func EvidenceFor(data []byte, awb, ndr, action, key string, payload []byte) Evidence {
	var shipment struct {
		AWB      string
		Timeline []struct {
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
	state, _ := StateEvidence(data, awb, action, payload)
	return state
}

func (c *Client) Reconcile(ctx context.Context, token, awb, ndr, action, key string, payload []byte) (Evidence, error) {
	data, err := c.Shipment(ctx, token, awb)
	if err != nil {
		return Unknown, err
	}
	return EvidenceFor(data, awb, ndr, action, key, payload), nil
}
