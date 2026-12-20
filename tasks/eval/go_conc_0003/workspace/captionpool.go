package captionpool

import (
	"sync"
)

type Result struct {
	Text string
	Err  error
}
type job struct {
	index int
	line  string
}
type completion struct {
	index  int
	result Result
}

func Process(lines []string, workers int, transform func(string) (string, error)) []Result {
	out := make([]Result, len(lines))
	if len(lines) == 0 {
		return out
	}
	if workers < 1 {
		workers = 1
	}
	if workers > len(lines) {
		workers = len(lines)
	}
	jobs := make(chan job)
	done := make(chan completion)
	var group sync.WaitGroup
	for range workers {
		group.Add(1)
		go func() {
			defer group.Done()
			for j := range jobs {
				v, e := transform(j.line)
				done <- completion{j.index, Result{v, e}}
			}
		}()
	}
	go func() {
		defer close(jobs)
		for i, v := range lines {
			jobs <- job{i, v}
		}
	}()
	go func() { group.Wait(); close(done) }()
	pos := 0
	for result := range done {
		out[pos] = result.result
		pos++
	}
	return out
}
