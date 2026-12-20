package stencilfield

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

func TestStencilShutdownRetainsBothInProgressJobs(t *testing.T) {
	ctx, stop := context.WithCancelCause(context.Background())
	defer stop(nil)
	reason := errors.New("job withdrawn")
	active := make(chan int, 2)
	release := make(chan struct{})
	done := make(chan Report, 1)
	jobs := []Job{{1, 0, 0, 1, 1}, {2, 0, 0, 1, 1}}
	go func() {
		r, _ := Run(ctx, 2, jobs, func(c context.Context, i int, _ Job) int {
			active <- i
			<-c.Done()
			if i == 1 {
				<-release
			}
			return 20 + i
		})
		done <- r
	}()
	for i := 0; i < 2; i++ {
		select {
		case <-active:
		case <-time.After(time.Second):
			close(release)
			stop(reason)
			t.Fatal("not all independent masks started")
		}
	}
	stop(reason)
	select {
	case bad := <-done:
		close(release)
		t.Fatalf("returned before second mask left: %+v", bad)
	case <-time.After(15 * time.Millisecond):
	}
	close(release)
	select {
	case r := <-done:
		if !r.Completed[0] || !r.Completed[1] || r.Values[0] != 20 || r.Values[1] != 21 {
			t.Fatalf("missing held stencil result: %+v", r)
		}
	case <-time.After(time.Second):
		t.Fatal("stencil shutdown did not finish")
	}
}
