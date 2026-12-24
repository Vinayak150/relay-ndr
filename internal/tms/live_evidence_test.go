package tms

import (
	"fmt"
	"testing"
)

func TestObservedCarrierState(t *testing.T) {
	for _, x := range []struct {
		action, fields, state, events string
		want                          Evidence
	}{
		{"reattempt", `{"date":"2026-12-24","slot":"evening"}`, `"status":"REATTEMPT_SCHEDULED","next_attempt":{"date":"2026-12-24","slot":"evening"}`, `{"event":"REATTEMPT_SCHEDULED","detail":"2026-12-24 evening: Customer confirmed"}`, Applied},
		{"reattempt", `{"date":"2026-12-24","slot":"morning"}`, `"status":"REATTEMPT_SCHEDULED","next_attempt":{"date":"2026-12-24","slot":"evening"}`, `{"event":"REATTEMPT_SCHEDULED","detail":"2026-12-24 evening: Customer confirmed"}`, Conflict},
		{"opt-out", `{}`, `"status":"NDR"`, `{"event":"CUSTOMER_OPTED_OUT","detail":""}`, Applied},
		{"payment-mode", `{"mode":"prepaid"}`, `"status":"NDR","payment_mode":"PREPAID_PENDING"`, `{"event":"PAYMENT_LINK_SENT","detail":"https://pay.dellivery.example/SYN"}`, Applied},
		{"payment-mode", `{"mode":"prepaid"}`, `"status":"NDR","payment_mode":"PREPAID_PENDING"`, `{"event":"PAYMENT_LINK_SENT","detail":"https://pay.dellivery.example.evil.test/SYN"}`, Conflict},
		{"rto", `{"reason":"confirmation"}`, `"status":"RTO_CONFIRMED"`, `{"event":"RTO_CONFIRMED","detail":"confirmation"},{"event":"DELIVERY_FAILED","detail":"new failure"}`, Unknown},
	} {
		data := fmt.Sprintf(`{"awb":"SYN","opted_out":true,%s,"timeline":[%s]}`, x.state, x.events)
		if got := EvidenceFor([]byte(data), "SYN", "N1", x.action, "key", []byte(x.fields)); got != x.want {
			t.Errorf("%s: %v want %v", x.action, got, x.want)
		}
	}
}

func TestReceiptIdentityBeforeStateFallback(t *testing.T) {
	for _, tc := range []struct {
		name, meta string
		want       Evidence
	}{
		{"unkeyed", "", Applied},
		{"foreign key", `"idempotency_key":"other",`, Conflict},
		{"foreign failure", `"ndr_id":"N2",`, Conflict},
		{"same failure", `"ndr_id":"N1",`, Applied},
	} {
		data := fmt.Sprintf(`{"awb":"SYN","status":"REATTEMPT_SCHEDULED","opted_out":false,"next_attempt":{"date":"2026-12-25","slot":"morning"},"timeline":[{%s"event":"REATTEMPT_SCHEDULED","detail":"2026-12-25 morning: confirmed"}]}`, tc.meta)
		if got := EvidenceFor([]byte(data), "SYN", "N1", "reattempt", "ours", []byte(`{"date":"2026-12-25","slot":"morning"}`)); got != tc.want {
			t.Errorf("%s got %v want %v", tc.name, got, tc.want)
		}
	}
}

func TestSupersededReceipt(t *testing.T) {
	const receipt = `{"idempotency_key":"ours","ndr_id":"N1","action":"reattempt","status":"applied","payload":{"slot":"morning"}}`
	const failure = `{"event":"DELIVERY_FAILED"}`
	for _, tc := range []struct {
		events string
		want   Evidence
	}{
		{failure + "," + receipt, Applied},
		{receipt + "," + failure, Conflict},
		{receipt + "," + receipt, Conflict},
	} {
		data := []byte(`{"awb":"SYN","timeline":[` + tc.events + `]}`)
		if got := EvidenceFor(data, "SYN", "N1", "reattempt", "ours", []byte(`{"slot":"morning"}`)); got != tc.want {
			t.Errorf("got %v want %v", got, tc.want)
		}
	}
}

func TestPaymentLinkSuppressedAfterStop(t *testing.T) {
	const link = "https://pay.dellivery.example/SYN"
	for _, tc := range []struct {
		stopped     bool
		event, want string
	}{
		{false, "", link},
		{true, "", ""},
		{false, `,{"event":"CUSTOMER_OPTED_OUT"}`, ""},
	} {
		data := fmt.Sprintf(`{"awb":"SYN","status":"NDR","opted_out":%t,"payment_mode":"PREPAID_PENDING","timeline":[{"event":"PAYMENT_LINK_SENT","detail":%q}%s]}`, tc.stopped, link, tc.event)
		state, got := StateEvidence([]byte(data), "SYN", "N", "payment-mode", "op", []byte(`{"mode":"prepaid"}`))
		if state != Applied || got != tc.want {
			t.Error("incorrect payment evidence or link disclosure")
		}
	}
}
