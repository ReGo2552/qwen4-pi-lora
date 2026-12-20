package gallery

import (
	"testing"
)

// The wall display receives updates through a subscription; its inspector reads Current.
func TestGalleryWallAndInspector(t *testing.T) {
	g := NewGallery()
	if _, ok := g.Current(); ok {
		t.Fatal("empty gallery has a current picture")
	}
	display, closeDisplay := g.Subscribe()
	defer closeDisplay()
	captions := []string{"stairs after rain", "south window", "", "theater entrance"}
	for i, caption := range captions {
		published := g.Publish(caption)
		received := <-display
		inspected, ok := g.Current()
		if !ok || published != inspected || received != published {
			t.Fatalf("frame %d: display=%+v inspector=%+v", i, received, inspected)
		}
		if received.Sequence != uint64(i+1) || received.Caption != caption {
			t.Fatalf("unexpected caption: %+v", received)
		}
	}
	// A newly mounted display should paint without waiting for another photo.
	late, off := g.Subscribe()
	defer off()
	current, _ := g.Current()
	if first := <-late; first != current {
		t.Fatalf("new display painted %+v want %+v", first, current)
	}
	closeDisplay()
	if _, open := <-display; open {
		t.Fatal("unmounted display remained attached")
	}
	g.Publish("east window")
	if got := <-late; got.Caption != "east window" {
		t.Fatal(got)
	}
}
