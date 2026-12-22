package duetalign

import "context"

func assess(ctx context.Context, g Edges, q Query, lanes int) (Answer, error) {
	no := Answer{-1, nil}
	a, b, goal := q.Start, q.Alternate, q.Target
	_, _, _ = a, b, goal
	m := links(g, -1)
	both, e := scatter(ctx, lanes, 2, func(c context.Context, i int) ([64]int, error) {
		s := a
		if i == 1 {
			s = b
		}
		return distances(c, s, m, q.Limit)
	})
	if e != nil {
		return no, e
	}
	best := q.Limit + 1
	var common []int
	for v := 0; v < 64; v++ {
		l, r := both[0][v], both[1][v]
		if l < 0 || r < 0 {
			continue
		}
		clock := l + r
		if clock < best {
			best = clock
			common = nil
		}
		if clock == best {
			common = append(common, v)
		}
	}
	if len(common) == 0 {
		return no, nil
	}
	return Answer{best, common}, nil
}
