package tms

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"time"
)

var ErrRead = errors.New("tms: unavailable or invalid response")
var pinPattern = regexp.MustCompile("^[1-9][0-9]{5}$")

// New creates one client per credential. Reuse across requests, pollers and writes.
func New(origin string) *Client {
	return &Client{BaseURL: origin, HTTP: &http.Client{Transport: &Gate{}, Timeout: 10 * time.Second}}
}
func (c *Client) read(ctx context.Context, token, path string, q url.Values) (json.RawMessage, error) {
	if !headerValue.MatchString(token) {
		return nil, ErrRejected
	}
	u, err := url.Parse(c.BaseURL)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, ErrRejected
	}
	u = u.JoinPath(path)
	u.RawQuery = q.Encode()
	var h http.Client
	if c.HTTP != nil {
		h = *c.HTTP
	}
	h.Timeout = 10 * time.Second
	h.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	for i := 0; i < 4; i++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
		if err != nil {
			return nil, ErrRejected
		}
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := h.Do(req)
		delay := time.Duration(1<<i)*250*time.Millisecond + time.Duration(rand.IntN(100))*time.Millisecond
		if err == nil {
			data, readErr := io.ReadAll(io.LimitReader(res.Body, 4<<20+1))
			res.Body.Close()
			if res.StatusCode == 200 && readErr == nil && len(data) <= 4<<20 && json.Valid(data) {
				return data, nil
			}
			if res.StatusCode == 429 {
				delay = max(delay, retryAfter(res.Header.Get("Retry-After"), time.Now()))
			} else if res.StatusCode < 500 && res.StatusCode != 200 {
				return nil, ErrRejected
			}
		}
		if i == 3 {
			break
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}
	}
	return nil, ErrRead
}
func (c *Client) Shipment(ctx context.Context, token, awb string) (json.RawMessage, error) {
	if _, err := c.endpoint(awb, "address"); err != nil {
		return nil, err
	}
	return c.read(ctx, token, "v1/shipments/"+awb, nil)
}
func (c *Client) Pincode(ctx context.Context, token, pin string) (json.RawMessage, error) {
	if !pinPattern.MatchString(pin) {
		return nil, ErrRejected
	}
	return c.read(ctx, token, "v1/pincodes/"+pin, nil)
}

// Pages streams raw pages so processing can begin before the feed is exhausted.
// The pilot documents next_page but does not specify the records field.
func (c *Client) Pages(ctx context.Context, token, awb string, visit func(json.RawMessage) error) error {
	if awb == "" {
		ctx = context.WithValue(ctx, feedRead{}, true)
	}
	q := url.Values{"status": {"open"}, "per_page": {"50"}}
	if awb != "" {
		if _, err := c.endpoint(awb, "address"); err != nil {
			return err
		}
		q.Set("awb", awb)
	}
	for page := 1; page <= 10000; {
		q.Set("page", strconv.Itoa(page))
		data, err := c.read(ctx, token, "v1/ndr", q)
		if err != nil {
			return err
		}
		var p struct {
			Next json.RawMessage `json:"next_page"`
		}
		if json.Unmarshal(data, &p) != nil || len(p.Next) == 0 {
			return ErrRead
		}
		var next int
		if string(p.Next) != "null" && (json.Unmarshal(p.Next, &next) != nil || next <= page) {
			return ErrRead
		}
		if err = visit(data); err != nil {
			return err
		}
		if next == 0 {
			return nil
		}
		page = next
	}
	return ErrRead
}
