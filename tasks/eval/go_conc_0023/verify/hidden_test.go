package closingqueue

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

func TestDrainBeforeEOF(t *testing.T) {
	q := New()
	q.Push("tape")
	q.Push("ink")
	q.Close()
	q.Close()
	for _, want := range []string{"tape", "ink"} {
		got, e := q.Pop(context.Background())
		if got != want || e != nil {
			t.Fatalf("lost accepted work after Close: %q, %v", got, e)
		}
	}
	_, e := q.Pop(context.Background())
	if !errors.Is(e, io.EOF) || q.Len() != 0 {
		t.Fatal(e)
	}
}
func TestCloseWakesEveryone(t *testing.T) {
	q := New()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	es := make(chan error, 8)
	for range 8 {
		go func() { _, e := q.Pop(ctx); es <- e }()
	}
	q.Close()
	for range 8 {
		if e := <-es; !errors.Is(e, io.EOF) {
			t.Fatal(e)
		}
	}
}
func TestCanceledCallerPreservesItem(t *testing.T) {
	q := New()
	q.Push("keep")
	c, stop := context.WithCancel(context.Background())
	stop()
	if _, e := q.Pop(c); !errors.Is(e, context.Canceled) || q.Len() != 1 {
		t.Fatal(e, q.Len())
	}
}
