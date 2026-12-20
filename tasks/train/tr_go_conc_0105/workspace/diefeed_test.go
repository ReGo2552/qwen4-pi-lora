package peakpress

import (
	"context"
	"errors"
	"testing"
)

func TestPressCountsOnlyAcceptedPeaks(t *testing.T) {
	src := make(chan Entry, len(roll)*2)
	for j := 0; j < 2; j++ {
		for _, e := range roll {
			src <- e
		}
	}
	close(src)
	refused := errors.New("die unavailable")
	calls := 0
	n, e := Engrave(context.Background(), src, func(context.Context, int) error {
		calls++
		if calls == 2 {
			return refused
		}
		return nil
	})
	if n != 1 || calls != 2 || !errors.Is(e, refused) {
		t.Fatalf("press receipts=%d calls=%d err=%v", n, calls, e)
	}
}
