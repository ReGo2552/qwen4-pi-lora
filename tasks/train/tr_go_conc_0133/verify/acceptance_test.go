package bookhinge

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestJoinAtAbandonment(t *testing.T) {
	ctx, stop := context.WithCancelCause(context.Background())
	reason := errors.New("bench reassigned")
	started, ended := make(chan struct{}), make(chan struct{})
	result := make(chan struct {
		r Report
		e error
	}, 1)
	go func() {
		r, e := Run(ctx, 1, samples[:2], func(c context.Context, i int, _ Job) int {
			if i != 0 {
				t.Errorf("deferred callback survived cancellation: %d", i)
				return 0
			}
			close(started)
			<-c.Done()
			close(ended)
			return 19
		})
		result <- struct {
			r Report
			e error
		}{r, e}
	}()
	<-started
	stop(reason)
	select {
	case x := <-result:
		select {
		case <-ended:
		default:
			t.Fatal("returned before worker exit")
		}
		if !errors.Is(x.e, reason) || !x.r.Completed[0] || x.r.Completed[1] || x.r.Values[0] != 19 {
			t.Fatalf("partial result %+v %v", x.r, x.e)
		}
	case <-time.After(time.Second):
		t.Fatal("worker pool did not join")
	}
}
func TestAllEdgesNotJustLast(t *testing.T) {
	jobs := []Job{samples[0], samples[2], samples[1], samples[2], samples[0]}
	d := Predecessors(jobs)
	if len(d[2]) != 1 || d[2][0] != 0 {
		t.Fatalf("nonadjacent dependency=%v", d[2])
	}
	found := false
	for _, p := range d[4] {
		if p == 2 {
			found = true
		}
	}
	if !found {
		t.Fatalf("reverse admission=%v", d[4])
	}
}
func TestZeroWidthAndEmpty(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	rep, e := Run(ctx, 0, samples[:1], func(context.Context, int, Job) int { return -42 })
	if e != nil || !rep.Completed[0] || rep.Values[0] != -42 {
		t.Fatalf("width zero: %+v %v", rep, e)
	}
	_, e = Run(ctx, 1, nil, func(context.Context, int, Job) int { t.Fatal("empty run invoked"); return 0 })
	if e != nil {
		t.Fatal(e)
	}
}

func TestProofreaderLeavingDoesNotStopTheBindery(t *testing.T) {
	release := make(chan struct{})
	started := make(chan struct{})
	b := StartBinding(context.Background(), 1, []Job{{Book: 4, Leaf: 3, Edge: 1, Sew: 1}}, func(c context.Context, i int, _ Job) int {
		close(started)
		select {
		case <-release:
			return 81
		case <-c.Done():
			return -1
		}
	})
	select {
	case <-started:
	case <-time.After(time.Second):
		close(release)
		t.Fatal("bindery did not start")
	}
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := b.Wait(gone); !errors.Is(e, context.Canceled) {
		close(release)
		t.Fatalf("departing proofreader got %v", e)
	}
	close(release)
	live, end := context.WithTimeout(context.Background(), time.Second)
	defer end()
	r, e := b.Wait(live)
	if e != nil || len(r.Values) != 1 || r.Values[0] != 81 || !r.Completed[0] {
		t.Fatalf("one observer canceled the batch: %+v/%v", r, e)
	}
	r.Values[0] = 300
	other, e := b.Wait(live)
	if e != nil || other.Values[0] != 81 {
		t.Fatal("result shared between desks")
	}
}
