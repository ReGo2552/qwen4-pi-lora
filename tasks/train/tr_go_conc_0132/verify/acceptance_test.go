package brushbasin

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

func TestWaitingForBrushDoesNotTakeSecondWashBay(t *testing.T) {
	ctx, stop := context.WithTimeout(context.Background(), 350*time.Millisecond)
	defer stop()
	freshWater := make(chan struct{})
	jobs := []Job{{8, 1, 2, 0}, {8, 2, 2, 0}, {7, 4, 1, 0}}
	r, e := Run(ctx, 2, jobs, func(c context.Context, i int, _ Job) int {
		if i == 0 {
			select {
			case <-freshWater:
				return 12
			case <-c.Done():
				return -1
			}
		}
		if i == 2 {
			close(freshWater)
		}
		return i
	})
	if e != nil || r.Values[0] != 12 || !r.Completed[1] || !r.Completed[2] {
		t.Fatalf("waiting brush displaced a usable bay: %+v %v", r, e)
	}
}
