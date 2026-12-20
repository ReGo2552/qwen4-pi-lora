package cassetteend

import (
	"context"
	"io"
	"sync/atomic"
	"testing"
	"time"
)

type tape struct {
	entered, shut chan struct{}
	n             atomic.Int32
}

func (t *tape) Read([]byte) (int, error) { close(t.entered); <-t.shut; return 0, io.ErrClosedPipe }
func (t *tape) Close() error {
	if t.n.Add(1) == 1 {
		close(t.shut)
	}
	return nil
}
func TestInterruptsRead(t *testing.T) {
	r := &tape{entered: make(chan struct{}), shut: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { _, e := ReadOwned(ctx, r); done <- e }()
	select {
	case <-r.entered:
	case e := <-done:
		t.Fatalf("reader rejected a live cancelable cassette: %v", e)
	case <-time.After(time.Second):
		t.Fatal("reader not called")
	}
	cancel()
	if e := receiveWithin(t, done); e != context.Canceled || r.n.Load() != 1 {
		t.Fatal(e, r.n.Load())
	}
}
