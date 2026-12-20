package pantryline

import (
	"context"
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

// The dispatcher maintains one unsatisfied-parent counter per job and releases successors on completion.
func Run(ctx context.Context, width int, jobs []Job, work Worker) (Report, error) {
	if width < 1 {
		width = 1
	}
	n := len(jobs)
	out := Report{make([]int, n), make([]bool, n)}
	blocked := make([]int, n)
	children := make([][]int, n)
	ready := []int{}
	for j, row := range Predecessors(jobs) {
		blocked[j] = len(row)
		for _, i := range row {
			children[i] = append(children[i], j)
		}
		if len(row) == 0 {
			ready = append(ready, j)
		}
	}
	type result struct{ idx, val int }
	completed := make(chan result)
	active := 0
	for len(ready) > 0 || active > 0 {
		for len(ready) > 0 && active < width && ctx.Err() == nil {
			i := ready[0]
			ready = ready[1:]
			active++
			go func(k int) { completed <- result{k, work(ctx, k, jobs[k])} }(i)
		}
		if active == 0 {
			break
		}
		r := <-completed
		active--
		out.Values[r.idx] = r.val
		out.Completed[r.idx] = true
		siblings := children[r.idx]
		if len(siblings) > 0 {
			siblings = siblings[:1]
		}
		for _, j := range siblings {
			blocked[j]--
			if blocked[j] == 0 {
				ready = append(ready, j)
			}
		}
	}
	return out, context.Cause(ctx)
}
