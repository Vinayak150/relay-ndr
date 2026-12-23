package tms

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestPagedRecovery(t *testing.T) {
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/ndr" || r.URL.Query().Get("awb") != "DLV1" || r.Header.Get("Authorization") != "Bearer fake" {
			t.Error("bad request")
		}
		switch count.Add(1) {
		case 1:
			w.WriteHeader(500)
		case 2:
			fmt.Fprint(w, `{"next_page":2}`)
		case 3:
			if r.URL.Query().Get("page") != "2" {
				t.Error("wrong page")
			}
			fmt.Fprint(w, `{"next_page":null}`)
		default:
			fmt.Fprint(w, `{"next_page":1}`)
		}
	}))
	defer srv.Close()
	c := Client{BaseURL: srv.URL}
	n := 0
	visit := func(json.RawMessage) error { n++; return nil }
	if err := c.Pages(context.Background(), "fake", "DLV1", visit); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	if err := c.Pages(context.Background(), "fake", "DLV1", visit); err != ErrRead {
		t.Fatal("loop accepted")
	}
	if _, err := c.Pincode(context.Background(), "fake", "41102"); err != ErrRejected || count.Load() != 4 {
		t.Fatal("invalid pin sent")
	}
}
