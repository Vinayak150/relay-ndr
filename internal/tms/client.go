// Package tms sends shipment writes. The durable runner owns all retries.
package tms

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	BaseURL string
	HTTP    *http.Client
}

var (
	ErrUncertain = errors.New("tms: write outcome uncertain")
	ErrRejected  = errors.New("tms: write rejected")
	safeAWB      = regexp.MustCompile(`^[A-Za-z0-9._~-]+$`)
	headerValue  = regexp.MustCompile(`^[!-~]+$`)
)

// RateLimitError reports a 429. Zero leaves the delay to the runner's backoff.
type RateLimitError struct {
	RetryAfter time.Duration
}

func (*RateLimitError) Error() string { return "tms: rate limited" }
func (*RateLimitError) Unwrap() error { return ErrUncertain }

func retryAfter(value string, now time.Time) time.Duration {
	value = strings.TrimSpace(value)
	if seconds, err := strconv.ParseUint(value, 10, 64); err == nil {
		const longest = time.Duration(1<<63 - 1)
		if seconds > uint64(longest/time.Second) {
			return longest
		}
		return time.Duration(seconds) * time.Second
	}
	if date, err := http.ParseTime(value); err == nil && date.After(now) {
		return date.Sub(now)
	}
	return 0
}

func (c *Client) endpoint(awb, action string) (string, error) {
	switch action {
	case "reattempt", "address", "payment-mode", "rto", "opt-out":
	default:
		return "", ErrRejected
	}
	if !safeAWB.MatchString(awb) || awb == "." || awb == ".." {
		return "", ErrRejected
	}
	u, err := url.Parse(c.BaseURL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" ||
		u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return "", ErrRejected
	}
	return u.JoinPath("v1", "shipments", awb, action).String(), nil
}

// Write makes one attempt. Reuse the same key and payload after ErrUncertain.
func (c *Client) Write(ctx context.Context, token, awb, action, key string, payload []byte) error {
	endpoint, err := c.endpoint(awb, action)
	if err != nil || !headerValue.MatchString(token) || !headerValue.MatchString(key) || !json.Valid(payload) {
		return ErrRejected
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return ErrRejected
	}
	// Idempotency-Key otherwise permits net/http to replay a rewindable POST.
	req.GetBody = nil
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Idempotency-Key", key)
	req.Header.Set("Content-Type", "application/json")

	var client http.Client
	if c.HTTP != nil {
		client = *c.HTTP
	}
	const limit = 10 * time.Second
	if client.Timeout <= 0 || client.Timeout > limit {
		client.Timeout = limit
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req)
	if err != nil {
		return ErrUncertain
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case 200, 201, 204:
		if _, err := io.Copy(io.Discard, resp.Body); err != nil {
			return ErrUncertain
		}
		return nil
	case 429:
		return &RateLimitError{RetryAfter: retryAfter(resp.Header.Get("Retry-After"), time.Now())}
	case 400, 401, 403, 404, 405, 406, 410, 411, 412, 413, 414, 415, 416, 417, 422, 428, 431, 451:
		return ErrRejected
	default:
		return ErrUncertain
	}
}
