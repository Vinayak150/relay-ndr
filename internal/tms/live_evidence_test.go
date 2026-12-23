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
