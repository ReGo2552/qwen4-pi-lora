package chordmask

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestAlternateProgram(t *testing.T) {
	rows := []Entry{{6, "tap", 9}, {6, "tap", 7}, {6, "tap", 2}, {6, "print", 0}, {6, "print", 0}, {6, "rest", 0}, {6, "print", 0}}
	rows = append([]Entry{{6, "?", 987}}, rows...)
	assertWrites(t, rows, []Print{{6, 2}, {6, 7}, {6, 2}, {6, 7}}, 1)
}
func TestOutputOwnedByCaller(t *testing.T) {
	src := make(chan Entry)
	close(src)
	out := make(chan Print, 1)
	if n, err := Run(context.Background(), src, out); err != nil || n != (Tally{}) {
		t.Fatalf("empty stream: %+v %v", n, err)
	}
	out <- Print{11, 99}
	if got := <-out; got.Value != 99 {
		t.Fatal(got)
	}
}
func TestDisconnectSink(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	input := make(chan Entry)
	sink := make(chan Print)
	result := make(chan struct {
		t Tally
		e error
	}, 1)
	go func() {
		n, e := Run(ctx, input, sink)
		result <- struct {
			t Tally
			e error
		}{n, e}
	}()
	var sent int
	timer := time.NewTimer(80 * time.Millisecond)
	defer timer.Stop()
loop:
	for _, e := range roll {
		select {
		case input <- e:
			sent++
		case <-timer.C:
			break loop
		}
	}
	close(input)
	cancel()
	select {
	case r := <-result:
		if !errors.Is(r.e, context.Canceled) || r.t.Printed != 0 {
			t.Fatalf("disconnect after %d delivered writes: %+v/%v", sent, r.t, r.e)
		}
	case <-time.After(time.Second):
		t.Fatal("writer remained blocked")
	}
}
func TestFinishOrder(t *testing.T) {
	seq := append([]Entry(nil), roll...)
	for _, e := range roll {
		e.Lane = 3
		seq = append(seq, e)
	}
	want := append([]Print{}, beforeClose...)
	for _, v := range beforeClose {
		want = append(want, Print{3, v.Value})
	}
	for _, lane := range []int{9, 3} {
		for _, v := range closing {
			want = append(want, Print{lane, v.Value})
		}
	}
	assertWrites(t, seq, want, 2)
}
