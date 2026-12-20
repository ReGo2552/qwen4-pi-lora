package cassetteend

import (
	"bytes"
	"context"
	"io"
	"sync/atomic"
	"testing"
	"time"
)

func hiddenReceive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	select {
	case v, ok := <-ch:
		if !ok {
			t.Fatal("channel closed before a value arrived")
		}
		return v
	case <-timer.C:
		t.Fatal("no reply before watchdog")
	}
	var zero T
	return zero
}
func hiddenEnded(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	select {
	case <-ch:
	case <-timer.C:
		t.Fatal("operation stalled")
	}
}

type owned struct {
	*bytes.Reader
	n atomic.Int32
}

func (r *owned) Close() error { r.n.Add(1); return nil }

type readyTape struct {
	io.ReadCloser
	onRead chan struct{}
}

func (r readyTape) Read(p []byte) (int, error) { close(r.onRead); return r.ReadCloser.Read(p) }
func TestNormalAndDelayedCancel(t *testing.T) {
	a := &owned{Reader: bytes.NewReader([]byte("film"))}
	v, e := ReadOwned(context.Background(), a)
	if string(v) != "film" || e != nil || a.n.Load() != 1 {
		t.Fatal(v, e, a.n.Load())
	}
	r, w := io.Pipe()
	defer w.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{})
	done := make(chan error, 1)
	go func() { _, err := ReadOwned(ctx, readyTape{r, started}); done <- err }()
	select {
	case <-started:
	case err := <-done:
		t.Fatalf("live read ended too soon: %v", err)
	case <-time.After(time.Second):
		t.Fatal("read did not arrive")
	}
	cancel()
	if err := hiddenReceive(t, done); err != context.Canceled {
		t.Fatal(err)
	}
}
