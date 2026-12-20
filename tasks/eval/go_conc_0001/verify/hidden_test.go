package gallery

import (
	"sync"
	"testing"
)

func TestSlowDisplaysCoalesce(t *testing.T) {
	g := NewGallery()
	a, off := g.Subscribe()
	b, stop := g.Subscribe()
	defer stop()
	g.Publish("one")
	g.Publish("two")
	g.Publish("three")
	for _, in := range []<-chan Frame{a, b} {
		if v := <-in; v != (Frame{3, "three"}) {
			t.Fatalf("slow display retained %+v", v)
		}
	}
	off()
	g.Publish("four")
	if v := <-b; v.Sequence != 4 {
		t.Fatal(v)
	}
}
func TestConcurrentPublishers(t *testing.T) {
	g := NewGallery()
	ch, off := g.Subscribe()
	defer off()
	var w sync.WaitGroup
	for range 8 {
		w.Add(1)
		go func() {
			defer w.Done()
			for range 16 {
				g.Publish("x")
			}
		}()
	}
	w.Wait()
	v := <-ch
	latest, _ := g.Current()
	if v != latest || v.Sequence != 128 {
		t.Fatal(v, latest)
	}
}
