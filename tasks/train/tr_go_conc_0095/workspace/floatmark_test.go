package basincatch

import (
	"context"
	"testing"
)

func TestSoundingSkipsUnmeasuredPoints(t *testing.T) {
	m := New()
	m.Patch(opening...)
	m.Patch(finishing)
	if _, ok := m.Try(inquiry); !ok {
		t.Fatal("published shape still unavailable")
	}
	keys := make(chan int, 2)
	keys <- 999
	keys <- inquiry
	close(keys)
	var out []Reading
	if e := m.Sound(context.Background(), keys, func(r Reading) { m.Sheet(); out = append(out, r) }); e != nil || len(out) != 1 || out[0].Value != answer {
		t.Fatalf("sounding %+v, %v", out, e)
	}
}
