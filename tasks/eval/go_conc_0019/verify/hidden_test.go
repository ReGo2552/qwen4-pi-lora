package displaycache

import (
	"sync"
	"testing"
	"time"
)

func TestOldPaintCannotReplaceNew(t *testing.T) {
	c := New()
	c.Read("lobby", func() string { return "map" })
	start, finish := make(chan struct{}), make(chan struct{})
	var once sync.Once
	release := func() { once.Do(func() { close(finish) }) }
	defer release()
	answer := make(chan string, 1)
	go func() { answer <- c.Read("hall", func() string { close(start); <-finish; return "old" }) }()
	<-start
	newDone := make(chan struct{})
	go func() { c.Forget("hall"); c.Read("hall", func() string { return "new" }); close(newDone) }()
	select {
	case <-newDone:
	case <-time.After(2 * time.Second):
		t.Fatal("blocked by stale renderer")
	}
	release()
	<-answer
	if v, ok := c.Peek("hall"); !ok || v != "new" {
		t.Fatalf("old paint repopulated cache: %q", v)
	}
	if v, ok := c.Peek("lobby"); !ok || v != "map" {
		t.Fatal(v, ok)
	}
}
func TestForgetMissInFlight(t *testing.T) {
	c := New()
	started, end, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() { defer close(done); c.Read("ink", func() string { close(started); <-end; return "old" }) }()
	<-started
	c.Forget("ink")
	close(end)
	<-done
	if _, ok := c.Peek("ink"); ok {
		t.Fatal("forgotten key appeared")
	}
}
