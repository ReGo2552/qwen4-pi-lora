package punchlineexchange

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

type result struct {
	line string
	err  error
}

func queued(t *testing.T, desk *Table, id int) {
	t.Helper()
	until := time.Now().Add(time.Second)
	for !desk.Occupied(id) {
		if time.Now().After(until) {
			t.Fatalf("table %d never got a writer", id)
		}
		time.Sleep(time.Millisecond)
	}
}
func submit(d *Table, ctx context.Context, id int, line string) <-chan result {
	out := make(chan result, 1)
	go func() { v, e := d.Trade(ctx, id, line); out <- result{v, e} }()
	return out
}
func receipt(t *testing.T, ch <-chan result) result {
	t.Helper()
	select {
	case r := <-ch:
		return r
	case <-time.After(time.Second):
		t.Fatal("unpaired writer was left behind")
		return result{}
	}
}
func TestEachWriterSeesOtherPunchline(t *testing.T) {
	d := New()
	ctx, stop := context.WithTimeout(context.Background(), time.Second)
	defer stop()
	one := submit(d, ctx, 4, "I said Tuesday.")
	queued(t, d, 4)
	two := submit(d, ctx, 4, "It was a hat.")
	a, b := receipt(t, one), receipt(t, two)
	if a.err != nil || b.err != nil || a.line != "It was a hat." || b.line != "I said Tuesday." {
		t.Fatalf("one=%+v two=%+v", a, b)
	}
	if d.Occupied(4) {
		t.Fatal("finished pair still at table")
	}
}
func TestWithdrawalCannotClaimPartnerAlreadyMatched(t *testing.T) {
	d := New()
	ctx, stop := context.WithCancel(context.Background())
	stop()
	w := &caller{ctx: ctx, paired: true, partner: "kept"}
	if got, e := d.withdraw(7, w); got != "kept" || e != nil {
		t.Fatalf("lost confirmed handoff: %q %v", got, e)
	}
}
func TestOtherTablesRemainSeparate(t *testing.T) {
	d := New()
	ctx, stop := context.WithTimeout(context.Background(), time.Second)
	defer stop()
	left, right := submit(d, ctx, 1, "L"), submit(d, ctx, 2, "R")
	queued(t, d, 1)
	queued(t, d, 2)
	r2 := submit(d, ctx, 2, "B")
	if a, b := receipt(t, right), receipt(t, r2); a.line != "B" || b.line != "R" {
		t.Fatal(a, b)
	}
	if !d.Occupied(1) {
		t.Fatal("wrong table was consumed")
	}
	l2 := submit(d, ctx, 1, "")
	if a, b := receipt(t, left), receipt(t, l2); a.err != nil || a.line != "" || b.line != "L" {
		t.Fatal(a, b)
	}
}
func TestPreCancelledVisitorNeverTakesWaitingSlip(t *testing.T) {
	d := New()
	live, finish := context.WithTimeout(context.Background(), time.Second)
	defer finish()
	first := submit(d, live, 8, "key")
	queued(t, d, 8)
	gone, stop := context.WithCancel(context.Background())
	stop()
	if _, e := d.Trade(gone, 8, "late"); !errors.Is(e, context.Canceled) {
		t.Fatalf("pre-cancel: %v", e)
	}
	second := submit(d, live, 8, "on time")
	if a, b := receipt(t, first), receipt(t, second); a.line != "on time" || b.line != "key" {
		t.Fatal(a, b)
	}
}
func TestSymmetricPairsUnderContention(t *testing.T) {
	d := New()
	ctx, stop := context.WithTimeout(context.Background(), 2*time.Second)
	defer stop()
	const n = 20
	got := make([]string, n)
	var team sync.WaitGroup
	start := make(chan struct{})
	for j := 0; j < n; j++ {
		team.Add(1)
		go func(i int) {
			defer team.Done()
			<-start
			line, e := d.Trade(ctx, 1, fmt.Sprint(i))
			if e != nil {
				t.Error(e)
				return
			}
			got[i] = line
		}(j)
	}
	close(start)
	team.Wait()
	for i, peer := range got {
		var j int
		if _, e := fmt.Sscan(peer, &j); e != nil || j < 0 || j >= n || j == i || got[j] != fmt.Sprint(i) {
			t.Fatalf("not reciprocal: %d->%q pairs=%v", i, peer, got)
		}
	}
}
