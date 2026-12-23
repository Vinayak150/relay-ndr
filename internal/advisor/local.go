// Package advisor ranks pre-approved clarification topics. No customer
// text, credentials, identifiers, addresses or write interface cross this boundary.
package advisor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"relay/internal/chat"
	"time"
)

type Local struct {
	client   *http.Client
	endpoint string
}

func New() *Local {
	return &Local{client: &http.Client{Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }, Transport: &http.Transport{}}, endpoint: "http://127.0.0.1:11434/api/chat"}
}
func (a *Local) Choose(ctx context.Context, candidates []chat.Topic, reason string) (chat.Topic, error) {
	if len(candidates) < 2 || len(candidates) > 3 {
		return "", errors.New("invalid candidates")
	}
	for _, t := range candidates {
		switch t {
		case chat.TopicScope, chat.TopicDay, chat.TopicSlot, chat.TopicPayment, chat.TopicPin, chat.TopicLandmark:
		default:
			return "", errors.New("invalid topic")
		}
	}
	switch reason {
	case "CUSTOMER_REFUSED", "ADDRESS_ISSUE", "COD_NOT_READY", "FUTURE_DELIVERY_REQUESTED", "CUSTOMER_NOT_REACHABLE":
	default:
		reason = "unknown"
	}
	payload := map[string]any{"model": "hf.co/unsloth/Qwen3.8-27B-GGUF:UD-Q4_K_M", "stream": false, "think": false, "keep_alive": "30s", "options": map[string]any{"temperature": 0, "num_ctx": 1024, "num_predict": 24}, "format": map[string]any{"type": "object", "properties": map[string]any{"topic": map[string]any{"type": "string", "enum": candidates}}, "required": []string{"topic"}, "additionalProperties": false}, "messages": []map[string]string{{"role": "system", "content": "Choose a clarification topic from the allowed enum. scope asks what the customer wants without committing. day asks date, slot asks time window. If scope is allowed and intent is uncertain, prefer scope."}, {"role": "user", "content": reason}}}
	b, e := json.Marshal(payload)
	if e != nil {
		return "", e
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, a.endpoint, bytes.NewReader(b))
	if e != nil {
		return "", e
	}
	req.Header.Set("Content-Type", "application/json")
	resp, e := a.client.Do(req)
	if e != nil {
		return "", errors.New("advisor unavailable")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", errors.New("advisor unavailable")
	}
	var out struct{ Message struct{ Content string } }
	raw, e := io.ReadAll(io.LimitReader(resp.Body, 16385))
	if e != nil || len(raw) > 16384 || json.Unmarshal(raw, &out) != nil {
		return "", errors.New("advisor invalid")
	}
	var choice struct{ Topic chat.Topic }
	d := json.NewDecoder(bytes.NewBufferString(out.Message.Content))
	d.DisallowUnknownFields()
	if d.Decode(&choice) != nil || d.Decode(new(any)) != io.EOF {
		return "", errors.New("advisor invalid")
	}
	for _, t := range candidates {
		if t == choice.Topic {
			return t, nil
		}
	}
	return "", errors.New("advisor outside allowed topics")
}
