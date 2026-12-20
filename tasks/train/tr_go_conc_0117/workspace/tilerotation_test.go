package tilerotation

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"
)

var roll = []Entry{{9, "show", 0}, {9, "spin", -1}, {9, "show", 0}, {9, "show", 0}, {9, "reset", 0}, {9, "show", 0}}
var expected = []Print{{9, 0}, {9, 3}, {9, 0}}
var beforeClose = []Print{{9, 0}, {9, 3}, {9, 0}}
var closing = []Print{}

func capture(in []Entry) ([]Print, Tally, error) {
	src := make(chan Entry, len(in))
	for _, e := range in {
		src <- e
	}
	close(src)
	sink := make(chan Print, 128)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	count, err := Run(ctx, src, sink)
	close(sink)
	rows := []Print{}
	for row := range sink {
		rows = append(rows, row)
	}
	return rows, count, err
}
func assertWrites(t *testing.T, seq []Entry, want []Print, nclosed int) {
	t.Helper()
	got, s, err := capture(seq)
	if err != nil {
		t.Fatalf("stream returned %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("emissions=%v want %v", got, want)
	}
	if s != (Tally{len(seq), len(want), nclosed}) {
		t.Fatalf("stream counters=%+v", s)
	}
}
func TestClosedRoll(t *testing.T) { assertWrites(t, roll, expected, 1) }
func TestRestartLane(t *testing.T) {
	seq := append([]Entry{{7, "/", 0}}, roll...)
	seq = append(seq, Entry{9, "/", 0}, Entry{9, "/", 0})
	seq = append(seq, roll...)
	want := append([]Print{}, expected...)
	want = append(want, expected...)
	assertWrites(t, seq, want, 2)
}
func TestIndependentLanes(t *testing.T) {
	seq := []Entry{}
	for _, e := range roll {
		seq = append(seq, e)
		e.Lane = 3
		seq = append(seq, e)
	}
	// Explicit close controls write order even if end-of-input uses a different rule.
	seq = append(seq, Entry{3, "/", 0}, Entry{9, "/", 0})
	want := []Print{}
	// Keep outputs for each action adjacent, including multi-value actions.
	p := new(Page)
	for _, e := range roll {
		vals := p.Input(e.Kind, e.N)
		for _, v := range vals {
			want = append(want, Print{9, v})
		}
		for _, v := range vals {
			want = append(want, Print{3, v})
		}
	}
	for _, r := range closing {
		want = append(want, Print{3, r.Value})
	}
	want = append(want, closing...)
	assertWrites(t, seq, want, 2)
}
func TestCancellationBeforeRead(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	src := make(chan Entry, 1)
	src <- roll[0]
	sink := make(chan Print, 2)
	tally, err := Run(ctx, src, sink)
	if !errors.Is(err, context.Canceled) || tally != (Tally{}) || len(src) != 1 {
		t.Fatalf("pre-cancel: %+v %v left=%d", tally, err, len(src))
	}
}
func TestMultipleSessions(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rows, s, err := capture(roll)
			if err != nil || !reflect.DeepEqual(rows, expected) || s.Printed != len(expected) {
				t.Errorf("overlapping run: %v %v %+v", rows, err, s)
			}
		}()
	}
	wg.Wait()
}
func TestInterruptedInput(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	src := make(chan Entry)
	out := make(chan Print)
	result := make(chan error, 1)
	go func() { _, err := Run(ctx, src, out); result <- err }()
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("cancelled input waiter stayed blocked")
	}
}
