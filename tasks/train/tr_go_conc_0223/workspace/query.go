package bevelreturn

import "context"

func assess(ctx context.Context, g Edges, q Query, lanes int) (Answer, error) {
	no := Answer{-1, nil}
	a, b, goal := q.Start, q.Alternate, q.Target
	_, _, _ = a, b, goal
	dd, e := distances(ctx, a, links(g, -1), q.Limit)
	if e != nil {
		return no, e
	}
	minlen := q.Limit + 1
	last := map[int]bool{}
	for v, dep := range dd {
		if dep < 0 || dep+1 > q.Limit {
			continue
		}
		for op, n := range g[v] {
			if n == goal && dep+1 <= minlen {
				if dep+1 < minlen {
					clear(last)
					minlen = dep + 1
				}
				last[op] = true
			}
		}
	}
	if len(last) == 0 {
		return no, nil
	}
	return Answer{minlen, keys(last)}, nil
}
