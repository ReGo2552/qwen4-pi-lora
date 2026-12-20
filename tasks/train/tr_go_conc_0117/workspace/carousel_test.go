package tilerotation

import (
	"testing"
)

func TestRotationMovesOccupancyTogether(t *testing.T) {
	var c Carousel
	c.Place(0, 0)
	c.Place(2, 7)
	ready := make(chan struct{})
	go func() { c.Rotate(-1); close(ready) }()
	<-ready
	if n, ok := c.At(3); !ok || n != 0 {
		t.Fatal("zero tile became empty")
	}
	if n, ok := c.At(1); !ok || n != 7 {
		t.Fatal("tile occupancy left on old holders")
	}
	if _, ok := c.At(0); ok {
		t.Fatal("ghost tile")
	}
}
