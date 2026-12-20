package renderparcel

import (
	"testing"
)

func TestScratchReuse(t *testing.T) {
	gate := make(chan struct{})
	p := []byte{2, 5}
	done := (Raster{gate}).Submit(p)
	p[0] = 90
	close(gate)
	if n := receiveWithin(t, done); n != 7 {
		t.Fatal(n)
	}
}

func TestFinishesExactlyOnce(t *testing.T) {
	g := make(chan struct{})
	close(g)
	for _, seed := range [][]byte{nil, {}, {0}, {255, 255}} {
		done := (Raster{g}).Submit(seed)
		want := 0
		for _, v := range seed {
			want += int(v)
		}
		if v := receiveWithin(t, done); v != want {
			t.Fatal(v, want)
		}
		if _, open := <-done; open {
			t.Fatal("duplicate completion")
		}
	}
}
