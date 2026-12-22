package diamondrelay

import (
	"context"
	"errors"
	"testing"
)

func TestSurveyNeverPromotesATail(t *testing.T) {
	in := make(chan Raster, 3)
	in <- patterned(2, 2)
	in <- patterned(3, 2)
	in <- patterned(4, 2)
	close(in)
	out := make(chan []Raster, 4)
	if e := SurveyRounds(context.Background(), 2, in, out); e != nil {
		t.Fatal(e)
	}
	if len(out) != 1 {
		t.Fatalf("got %d packets from three sheets with width two", len(out))
	}
	only := <-out
	if len(only) != 2 || only[0].Height != 2 || only[1].Height != 3 {
		t.Fatal("packet order lost")
	}
	bad := make(chan Raster, 2)
	bad <- patterned(1, 2)
	bad <- Raster{}
	close(bad)
	if e := SurveyRounds(context.Background(), 2, bad, out); !errors.Is(e, ErrShape) || len(out) != 0 {
		t.Fatalf("partially published bad packet: %v", e)
	}
}
