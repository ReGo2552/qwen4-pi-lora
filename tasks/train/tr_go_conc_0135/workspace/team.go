package stagecurtain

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

// A callback occupies a worker only after its predecessors have released their completion signals.
func Run(ctx context.Context, width int, jobs []Job, work Worker) (Report, error) {
	if width < 1 {
		width = 1
	}
	report := Report{make([]int, len(jobs)), make([]bool, len(jobs))}
	deps := Predecessors(jobs)
	finished := make([]chan struct{}, len(jobs))
	for i := range finished {
		finished[i] = make(chan struct{})
	}
	permits := make(chan struct{}, width)
	var team sync.WaitGroup
	for i, j := range jobs {
		team.Add(1)
		go func(index int, job Job) {
			defer team.Done()
			defer close(finished[index])
			for _, older := range deps[index] {
				select {
				case <-finished[older]:
				case <-ctx.Done():
					return
				}
			}
			for j := 0; j < index; j++ {
				if jobs[j] == job {
					select {
					case <-finished[j]:
						report.Values[index] = report.Values[j]
						report.Completed[index] = report.Completed[j]
						return
					case <-ctx.Done():
						return
					}
				}
			}
			select {
			case permits <- struct{}{}:
			case <-ctx.Done():
				return
			}
			defer func() { <-permits }()
			if ctx.Err() != nil {
				return
			}
			report.Values[index] = work(ctx, index, job)
			report.Completed[index] = true
		}(i, j)
	}
	team.Wait()
	return report, context.Cause(ctx)
}
