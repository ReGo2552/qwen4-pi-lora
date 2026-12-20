package gallery

import (
	"testing"
)

func TestGalleryJoin(t *testing.T) {
	g := NewGallery()
	if _, ok := g.Current(); ok {
		t.Fatal("empty gallery")
	}
	g.Publish("dawn")
	ch, unsubscribe := g.Subscribe()
	first := <-ch
	if first.Caption != "dawn" || first.Sequence != 1 {
		t.Fatal(first)
	}
	unsubscribe()
	unsubscribe()
	if _, ok := <-ch; ok {
		t.Fatal("subscription remained open")
	}
}
