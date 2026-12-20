package wipepad

import (
	"context"
	"testing"
	"time"
)

func TestAfterPanic(t *testing.T) {
	p := New(3)
	func() {
		defer func() {
			if recover() != "brush" {
				t.Error("wrong panic")
			}
		}()
		_ = p.With(context.Background(), func(b []byte) error { b[0] = 42; panic("brush") })
	}()
	ctx, stop := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer stop()
	if e := p.With(ctx, func(b []byte) error {
		if b[0] != 0 {
			t.Fatal(b)
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
}
