package catalogload

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type witnessed struct {
	context.Context
	request chan struct{}
	once    sync.Once
}

func (w *witnessed) Done() <-chan struct{} {
	w.once.Do(func() { close(w.request) })
	return w.Context.Done()
}
func TestFollowerCanLeave(t *testing.T) {
	start := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	defer once.Do(func() { close(release) })
	var calls atomic.Int32
	c := NewCatalog(func(k string) (string, error) {
		calls.Add(1)
		if k == "a" {
			close(start)
			<-release
		}
		return k, nil
	})
	leader := make(chan string, 1)
	go func() { v, _ := c.Lookup(context.Background(), "a"); leader <- v }()
	<-start
	base, cancel := context.WithCancel(context.Background())
	w := &witnessed{Context: base, request: make(chan struct{})}
	f := make(chan error, 1)
	go func() { _, e := c.Lookup(w, "a"); f <- e }()
	select {
	case <-w.request:
	case <-time.After(2 * time.Second):
		cancel()
		t.Fatal("waiter did not enter wait")
	}
	cancel()
	select {
	case e := <-f:
		if !errors.Is(e, context.Canceled) {
			t.Fatalf("cancel returned %v", e)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("stuck waiter")
	}
	v, e := c.Lookup(context.Background(), "b")
	if v != "b" || e != nil {
		t.Fatal(v, e)
	}
	once.Do(func() { close(release) })
	if <-leader != "a" || calls.Load() != 2 {
		t.Fatal("leader or independent key failed")
	}
}
func TestRetryErrors(t *testing.T) {
	n := 0
	err0 := errors.New("source offline")
	c := NewCatalog(func(string) (string, error) {
		n++
		if n == 1 {
			return "", err0
		}
		return "ready", nil
	})
	_, e := c.Lookup(context.Background(), "x")
	if !errors.Is(e, err0) {
		t.Fatal(e)
	}
	v, e := c.Lookup(context.Background(), "x")
	if e != nil || v != "ready" || n != 2 {
		t.Fatal(v, e, n)
	}
}
