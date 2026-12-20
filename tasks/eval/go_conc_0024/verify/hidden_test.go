package retryindex

import (
	"errors"
	"sync/atomic"
	"testing"
)

func TestTransientFailureAllowsAnotherAttempt(t *testing.T) {
	issue := errors.New("volume busy")
	n := 0
	i := New(func() (string, error) {
		n++
		if n == 1 {
			return "offline", issue
		}
		return "index-v2", nil
	})
	v, e := i.Get()
	if v != "offline" || !errors.Is(e, issue) {
		t.Fatal(v, e)
	}
	for range 2 {
		v, e = i.Get()
		if v != "index-v2" || e != nil {
			t.Fatalf("failed attempt stuck: %q %v", v, e)
		}
	}
	if n != 2 {
		t.Fatal(n)
	}
}
func TestSynchronizedSuccess(t *testing.T) {
	var calls atomic.Int32
	entered, end := make(chan struct{}), make(chan struct{})
	i := New(func() (string, error) {
		if calls.Add(1) == 1 {
			close(entered)
		}
		<-end
		return "map", nil
	})
	out := make(chan string, 16)
	go func() { v, _ := i.Get(); out <- v }()
	<-entered
	for range 15 {
		go func() { v, _ := i.Get(); out <- v }()
	}
	close(end)
	for range 16 {
		if v := <-out; v != "map" {
			t.Fatal(v)
		}
	}
	if n := calls.Load(); n != 1 {
		t.Fatal(n)
	}
}
