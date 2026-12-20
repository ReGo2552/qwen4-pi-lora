package cuecounterpoint

import (
	"context"
	"testing"
	"time"
)

func TestClosedLeftStillHasTwoPartnerNotes(t *testing.T) {
	l := make(chan int, 2)
	l <- 3
	l <- 8
	close(l)
	r := make(chan int)
	out := make(chan int, 2)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	ended := make(chan error, 1)
	go func() { ended <- Duet(ctx, l, r, out) }()
	for _, note := range []int{13, 20} {
		select {
		case r <- note:
		case <-ended:
			t.Fatal("left queue discarded early")
		case <-ctx.Done():
			t.Fatal("second performer blocked")
		}
	}
	select {
	case e := <-ended:
		if e != nil {
			t.Fatal(e)
		}
	case <-ctx.Done():
		t.Fatal("finished pairs did not release duet")
	}
	if len(out) != 2 || <-out != 10 || <-out != 12 {
		t.Fatal("incorrect duet intervals")
	}
}
