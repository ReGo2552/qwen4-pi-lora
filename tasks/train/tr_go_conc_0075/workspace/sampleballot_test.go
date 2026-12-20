package sampleballot

import (
	"context"
	"testing"
	"time"
)

func TestNoBallotIsNotApproval(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	board := make(chan Card)
	type result struct {
		n int
		e error
	}
	done := make(chan result, 1)
	go func() { n, e := Poll(ctx, []int{2, 3}, board); done <- result{n, e} }()
	next := func() Card {
		t.Helper()
		select {
		case x := <-board:
			return x
		case v := <-done:
			t.Fatalf("initial display ended before all cards: %+v", v)
		case <-time.After(time.Second):
			t.Fatal("no next card")
		}
		return Card{}
	}
	one := next()
	close(one.Reply)
	two := next()
	two.Reply <- true
	if x := receiveWithin(t, done); x.n != 1 || x.e != nil {
		t.Fatalf("closed ballot counted as approval: %+v", x)
	}
}
