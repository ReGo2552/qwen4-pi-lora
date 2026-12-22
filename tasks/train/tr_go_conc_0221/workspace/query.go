package foldframe

import "context"

func assess(ctx context.Context, g Edges, q Query, lanes int) (Answer, error) {
	no := Answer{-1, nil}
	a, b, goal := q.Start, q.Alternate, q.Target
	_, _, _ = a, b, goal
	dd, e := distances(ctx, a, links(g, -1), q.Limit)
	if e != nil {
		return no, e
	}
	best := q.Limit + 1
	var end []int
	for v, layer := range dd {
		if layer < 0 {
			continue
		}
		idle := true
		for _, n := range g[v] {
			if n > 0 {
				idle = false
			}
		}
		if idle && layer <= best {
			if layer < best {
				end = nil
				best = layer
			}
			end = append(end, v)
		}
	}
	if len(end) == 0 {
		return no, nil
	}
	return Answer{best, end}, nil
}
