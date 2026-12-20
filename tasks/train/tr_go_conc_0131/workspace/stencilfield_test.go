package stencilfield

import (
	"context"
	"reflect"
	"sync/atomic"
	"testing"
	"time"
)

var samples = []Job{Job{1, 0, 0, 4, 1}, Job{1, 2, 3, 2, 0}, Job{2, 0, 0, 4, 1}, Job{1, 2, 5, 1, 1}, Job{1, 4, 2, 1, 0}, Job{1, 2, 1, 0, 1}}

func TestAdmissionTable(t *testing.T) {
	for _, pair := range []struct {
		i, j  int
		block bool
	}{{0, 1, true}, {0, 2, false}, {1, 2, false}, {0, 3, false}, {0, 4, false}, {0, 5, false}} {
		a, b := samples[pair.i], samples[pair.j]
		if got := Conflict(a, b); got != pair.block {
			t.Errorf("%+v vs %+v: %v want %v", a, b, got, pair.block)
		}
		if got := Conflict(b, a); got != pair.block {
			t.Errorf("asymmetric %d/%d: %v", pair.i, pair.j, got)
		}
	}
}
func TestLiveAdmission(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	release := make(chan struct{})
	defer close(release)
	started := make(chan int, 3)
	runDone := make(chan Report, 1)
	go func() {
		rep, _ := Run(ctx, 3, samples[:3], func(ctx context.Context, i int, j Job) int {
			started <- i
			if i == 0 {
				select {
				case <-ctx.Done():
				case <-release:
				}
			}
			return 100 + i
		})
		runDone <- rep
	}()
	// Callback one conflicts with zero. Two is unrelated and must not wait behind either.
	seen := map[int]bool{}
	for len(seen) < 2 {
		select {
		case i := <-started:
			if i == 1 {
				t.Fatal("conflicting work overlapped")
			}
			seen[i] = true
		case <-ctx.Done():
			t.Fatal("independent callback did not run")
		}
	}
	release <- struct{}{}
	select {
	case i := <-started:
		if i != 1 {
			t.Fatalf("expected deferred callback, got %d", i)
		}
	case <-ctx.Done():
		t.Fatal("deferred callback never started")
	}
	rep := <-runDone
	if !reflect.DeepEqual(rep.Values, []int{100, 101, 102}) {
		t.Fatalf("results ordered by completion: %v", rep.Values)
	}
	if !reflect.DeepEqual(rep.Completed, []bool{true, true, true}) {
		t.Fatal(rep.Completed)
	}
}
func TestPreviewAndIndependentCopies(t *testing.T) {
	jobs := []Job{samples[0], samples[1], samples[2]}
	deps := Predecessors(jobs)
	if len(deps) != 3 || !reflect.DeepEqual(deps[1], []int{0}) || len(deps[2]) != 0 {
		t.Fatalf("preview=%v", deps)
	}
	deps[1][0] = 42
	if Predecessors(jobs)[1][0] != 0 {
		t.Fatal("shared writable edge list")
	}
	if len(Predecessors(nil)) != 0 {
		t.Fatal("empty list has dependencies")
	}
}
func TestWidthBound(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var live, max atomic.Int32
	jobs := []Job{samples[0], samples[2], samples[1], samples[2], samples[0]}
	rep, err := Run(ctx, 1, jobs, func(_ context.Context, i int, _ Job) int {
		n := live.Add(1)
		for {
			v := max.Load()
			if n <= v || max.CompareAndSwap(v, n) {
				break
			}
		}
		defer live.Add(-1)
		return -i
	})
	if err != nil || max.Load() != 1 {
		t.Fatalf("peak concurrency %d; %v", max.Load(), err)
	}
	for i := range jobs {
		if !rep.Completed[i] || rep.Values[i] != -i {
			t.Fatalf("lost position %d: %+v", i, rep)
		}
	}
}
func TestAlreadyCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := make(chan struct{}, 1)
	rep, e := Run(ctx, 2, samples, func(context.Context, int, Job) int {
		select {
		case called <- struct{}{}:
		default:
		}
		return 1
	})
	if e != context.Canceled || len(called) != 0 {
		t.Fatalf("canceled run called workers: %v/%d", e, len(called))
	}
	for _, done := range rep.Completed {
		if done {
			t.Fatal("canceled run marked completion")
		}
	}
}

func TestCancellationHasJoinedEveryStartedCallback(t *testing.T) {
	ctx, stop := context.WithCancelCause(context.Background())
	reason := context.DeadlineExceeded
	entered := make(chan int, 3)
	departed := make(chan int, 3)
	done := make(chan struct {
		r Report
		e error
	}, 1)
	go func() {
		r, e := Run(ctx, 3, samples[:3], func(ctx context.Context, index int, _ Job) int {
			entered <- index
			<-ctx.Done()
			departed <- index
			return 9 + index
		})
		done <- struct {
			r Report
			e error
		}{r, e}
	}()
	for j := 0; j < 2; j++ {
		select {
		case index := <-entered:
			if index == 1 {
				stop(reason)
				t.Fatal("dependent ran before original completed")
			}
		case <-time.After(time.Second):
			stop(reason)
			t.Fatal("independent jobs did not reach cancellation point")
		}
	}
	stop(reason)
	select {
	case final := <-done:
		if final.e != reason || len(departed) != 2 {
			t.Fatalf("returned before callbacks left: %v, exits %d", final.e, len(departed))
		}
		if !reflect.DeepEqual(final.r.Completed, []bool{true, false, true}) {
			t.Fatalf("partial finish flags: %v", final.r.Completed)
		}
		if final.r.Values[2] != 11 || final.r.Values[0] != 9 {
			t.Fatalf("lost completed callback values: %v", final.r.Values)
		}
	case <-time.After(time.Second):
		t.Fatal("canceled team never returned")
	}
}
