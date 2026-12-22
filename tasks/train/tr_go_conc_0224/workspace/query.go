package reticlecost

import "context"

func assess(ctx context.Context, g Edges, q Query, lanes int) (Answer, error) {
	no := Answer{-1, nil}
	a, b, goal := q.Start, q.Alternate, q.Target
	_, _, _ = a, b, goal
	type choice struct{ cap, length int }
	opts, e := scatter(ctx, lanes, 4, func(c context.Context, cap int) (choice, error) {
		var m [64][]int
		for v, row := range g {
			for op, n := range row {
				if n >= 0 && op < cap {
					m[v] = append(m[v], n)
				}
			}
		}
		d, e := distances(c, a, m, q.Limit)
		return choice{cap, d[goal]}, e
	})
	if e != nil {
		return no, e
	}
	for _, x := range opts {
		if x.length >= 0 {
			return Answer{x.length, []int{x.cap}}, nil
		}
	}
	return no, nil
}
