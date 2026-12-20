package bookhinge

import (
	"context"
	"sync"
)

type Report struct {
	Values    []int
	Completed []bool
}

// Predecessors is part of the preview API. Only direct conflicting earlier inputs are included.
func Predecessors(jobs []Job) [][]int {
	deps := make([][]int, len(jobs))
	for b := range jobs {
		for a := 0; a < b; a++ {
			if Conflict(jobs[a], jobs[b]) {
				deps[b] = append(deps[b], a)
			}
		}
	}
	return deps
}

type Worker func(context.Context, int, Job) int

// Workers claim eligible jobs from one condition variable. Callbacks never run while holding its mutex.
func Run(ctx context.Context, width int, jobs []Job, work Worker) (Report, error) {
	if width < 1 {
		width = 1
	}
	if width > len(jobs) {
		width = len(jobs)
	}
	out := Report{make([]int, len(jobs)), make([]bool, len(jobs))}
	deps := Predecessors(jobs)
	claimed := make([]bool, len(jobs))
	var mu sync.Mutex
	changed := sync.NewCond(&mu)
	done := 0
	stop := context.AfterFunc(ctx, func() { mu.Lock(); changed.Broadcast(); mu.Unlock() })
	defer stop()
	eligible := func() int {
		for i := range jobs {
			if claimed[i] {
				continue
			}
			ok := true
			for _, j := range deps[i] {
				if !out.Completed[j] {
					ok = false
					break
				}
			}
			if ok {
				return i
			}
		}
		return -1
	}
	var group sync.WaitGroup
	for j := 0; j < width; j++ {
		group.Add(1)
		go func() {
			defer group.Done()
			for {
				mu.Lock()
				i := -1
				for done < len(jobs) && ctx.Err() == nil {
					i = eligible()
					if i != -1 {
						break
					}
					changed.Wait()
				}
				if i == -1 {
					mu.Unlock()
					return
				}
				claimed[i] = true
				mu.Unlock()
				v := work(ctx, i, jobs[i])
				mu.Lock()
				out.Values[i] = v
				out.Completed[i] = true
				done++
				changed.Broadcast()
				mu.Unlock()
			}
		}()
	}
	group.Wait()
	return out, context.Cause(ctx)
}

// Binding lets multiple proof desks wait for the same live job. Only Stop or parent shutdown cancels it.
type Binding struct {
	done   chan struct{}
	stop   context.CancelCauseFunc
	report Report
	err    error
}

func StartBinding(parent context.Context, width int, jobs []Job, work Worker) *Binding {
	ctx, stop := context.WithCancelCause(parent)
	b := &Binding{done: make(chan struct{}), stop: stop}
	frozen := append([]Job(nil), jobs...)
	go func() { defer close(b.done); defer stop(nil); b.report, b.err = Run(ctx, width, frozen, work) }()
	return b
}
func (b *Binding) Stop(cause error) { b.stop(cause) }
func (b *Binding) Wait(ctx context.Context) (Report, error) {
	select {
	case <-ctx.Done():
		b.Stop(context.Cause(ctx))
		return Report{}, context.Cause(ctx)
	case <-b.done:
		return Report{append([]int(nil), b.report.Values...), append([]bool(nil), b.report.Completed...)}, b.err
	}
}
