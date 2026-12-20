package audiopairs

import (
	"context"
	"slices"
	"testing"
	"time"
)

func TestClosedRightWhileLeftIdle(t *testing.T) {
	r := make(chan int)
	close(r)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	o := Zip(ctx, make(chan int), r)
	select {
	case _, ok := <-o:
		if ok {
			t.Fatal("unexpected pair")
		}
	case <-time.After(750 * time.Millisecond):
		t.Fatal("idle left blocked right-hand closure")
	}
}
func TestOnlyCompletePairs(t *testing.T) {
	l, r := make(chan int, 3), make(chan int, 1)
	l <- 7
	l <- 9
	l <- 12
	r <- 5
	close(l)
	close(r)
	var got []Pair
	for p := range Zip(context.Background(), l, r) {
		got = append(got, p)
	}
	if !slices.Equal(got, []Pair{{7, 5}}) {
		t.Fatal(got)
	}
}
func TestCancellationWithNoConsumer(t *testing.T) {
	l, r := make(chan int, 1), make(chan int, 1)
	l <- 1
	r <- 2
	c, stop := context.WithCancel(context.Background())
	out := Zip(c, l, r)
	stop()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case _, ok := <-out:
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("worker never finished")
		}
	}
}
