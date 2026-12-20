package closingqueue

import (
	"context"
	"errors"
	"io"
	"testing"
)

func TestOneRequest(t *testing.T) {
	q := New()
	if !q.Push("binder") {
		t.Fatal("push")
	}
	s, e := q.Pop(context.Background())
	if s != "binder" || e != nil {
		t.Fatal(s, e)
	}
	q.Close()
	if q.Push("late") {
		t.Fatal("accepted after closing")
	}
	_, e = q.Pop(context.Background())
	if !errors.Is(e, io.EOF) {
		t.Fatal(e)
	}
}
