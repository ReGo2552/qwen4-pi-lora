package atlaspass

import (
	"context"
	"errors"
	"io"
	"strings"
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

type leaf struct {
	*strings.Reader
	closed int
	err    error
}

func (p *leaf) Close() error { p.closed++; return p.err }
func TestStopBeforeNextPage(t *testing.T) {
	bad := errors.New("paper")
	c := errors.New("closing")
	for _, give := range []error{nil, bad} {
		first := &leaf{Reader: strings.NewReader("ab"), err: c}
		next := &leaf{Reader: strings.NewReader("")}
		in := make(chan Page, 2)
		in <- first
		in <- next
		close(in)
		err := Run(context.Background(), in, func(r io.Reader) error {
			b, _ := io.ReadAll(r)
			if string(b) != "ab" {
				t.Fatal("second was read")
			}
			return give
		})
		want := give
		if want == nil {
			want = c
		}
		if err != want || first.closed != 1 || next.closed != 0 {
			t.Fatal(err, first.closed, next.closed)
		}
	}
}
