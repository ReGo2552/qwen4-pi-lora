package rollcall

import (
	"context"
	"testing"
)

func TestSoloRounds(t *testing.T) {
	b := New(1)
	for i := 0; i < 3; i++ {
		if err := b.Arrive(context.Background(), "solo"); err != nil {
			t.Fatal(err)
		}
	}
	if b.Round() != 3 || b.Waiting() != 0 {
		t.Fatal(b.Round(), b.Waiting())
	}
}
