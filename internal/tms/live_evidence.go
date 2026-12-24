package tms

import (
	"encoding/json"
	"net/url"
	"strings"
)

// StateEvidence proves the requested effect on the documented sandbox
// shipment. The live timeline does not expose operation keys or NDR IDs.
// It cannot establish which request caused the matching effect.
func StateEvidence(data []byte, awb, ndr, action, key string, payload []byte) (Evidence, string) {
	var s struct {
		AWB, Status, PaymentMode string
		Mode                     string            `json:"payment_mode"`
		OptedOut                 *bool             `json:"opted_out"`
		Next                     map[string]string `json:"next_attempt"`
		Address                  map[string]string
		Timeline                 []struct {
			Event, Detail string
			Key           string `json:"idempotency_key"`
			NDR           string `json:"ndr_id"`
		}
	}
	var f map[string]string
	if json.Unmarshal(data, &s) != nil || json.Unmarshal(payload, &f) != nil || s.AWB == "" || s.Status == "" || s.OptedOut == nil {
		return Unknown, ""
	}
	if s.AWB != awb {
		return Conflict, ""
	}
	event := ""
	detail := ""
	switch action {
	case "reattempt":
		event = "REATTEMPT_SCHEDULED"
	case "address":
		event = "ADDRESS_UPDATED"
	case "payment-mode":
		event = "PAYMENT_LINK_SENT"
	case "rto":
		event = "RTO_CONFIRMED"
	case "opt-out":
		event = "CUSTOMER_OPTED_OUT"
	default:
		return Unknown, ""
	}
	found, foreign := false, false
	stopped := *s.OptedOut
	// Never attribute an older action across a subsequent delivery failure.
	for _, x := range s.Timeline {
		if x.Event == "CUSTOMER_OPTED_OUT" {
			stopped = true
		}
		if x.Event == "DELIVERY_FAILED" {
			found = false
			detail = ""
		}
		if x.Event == event {
			found = true
			detail = x.Detail
			// Only the latest event for this action can explain the current state.
			foreign = (x.Key != "" && x.Key != key) || (x.NDR != "" && x.NDR != ndr)
		}
	}
	if !found {
		return Unknown, ""
	}
	if foreign {
		return Conflict, ""
	}
	switch action {
	case "reattempt":
		if s.Status == "REATTEMPT_SCHEDULED" && f["date"] != "" && f["slot"] != "" && s.Next["date"] == f["date"] && s.Next["slot"] == f["slot"] && strings.HasPrefix(detail, f["date"]+" "+f["slot"]+":") {
			return Applied, ""
		}
	case "address":
		if len(f) != 4 {
			return Unknown, ""
		}
		for _, k := range []string{"line1", "landmark", "city", "pincode"} {
			if f[k] == "" || s.Address[k] != f[k] {
				return Conflict, ""
			}
		}
		if detail == f["line1"]+", "+f["pincode"] {
			return Applied, ""
		}
	case "payment-mode":
		if f["mode"] == "prepaid" && (s.Mode == "PREPAID_PENDING" || s.Mode == "PREPAID") {
			if link := PaymentLink(detail); link != "" {
				if stopped {
					return Applied, ""
				}
				return Applied, link
			}
		}
	case "rto":
		if s.Status == "RTO_CONFIRMED" && f["reason"] != "" && detail == f["reason"] {
			return Applied, ""
		}
	case "opt-out":
		if *s.OptedOut {
			return Applied, ""
		}
	}
	return Conflict, ""
}

// Only the official sandbox payment origin observed in the carrier response.
func PaymentLink(raw string) string {
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "https" || u.Host != "pay.dellivery.example" || u.User != nil || u.Path == "" || u.Path == "/" || u.Fragment != "" || strings.ContainsAny(raw, "\r\n\t ") {
		return ""
	}
	return u.String()
}
