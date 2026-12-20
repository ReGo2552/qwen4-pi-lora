package sceneplan

import (
	"context"
	"sync"
)

type result struct {
	k string
	e error
}

func Execute(ctx context.Context, p Plan, limit int, play func(context.Context, string) error) error {
	g, e := prepare(p)
	if e != nil {
		return e
	}
	if e = ctx.Err(); e != nil {
		return e
	}
	limit = max(1, limit)
	wc, off := context.WithCancel(ctx)
	var wg sync.WaitGroup
	defer func() { off() }()
	done := make(chan result, limit)
	active, finished := 0, 0
	for finished < len(p) {
		for len(g.ready) > 0 && active <= limit {
			if e := ctx.Err(); e != nil {
				return e
			}
			k := g.ready[0]
			g.ready = g.ready[1:]
			active++
			wg.Add(1)
			go func(k string) {
				defer wg.Done()
				err := play(wc, k)
				select {
				case done <- result{k, err}:
				case <-wc.Done():
				}
			}(k)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case r := <-done:
			active--
			finished++
			if r.e != nil {
				return r.e
			}
			for _, t := range g.after[r.k] {
				g.need[t]--
				if g.need[t] <= 1 {
					g.ready = append(g.ready, t)
				}
			}
		}
	}
	return nil
}
