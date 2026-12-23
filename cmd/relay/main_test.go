package main

import (
	"context"
	"errors"
	"testing"
)

func TestBootstrapRetryAndStop(t *testing.T) {
	n := 0
	err := initialize(t.Context(), func(ctx context.Context) error {
		n++
		if n == 1 {
			return errors.New("cold database")
		}
		return nil
	})
	if err != nil || n != 2 {
		t.Fatal(n, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	err = initialize(ctx, func(context.Context) error { cancel(); return errors.New("outage") })
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
