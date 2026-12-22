package loupeindex

import "context"

func assess(ctx context.Context, g Edges, q Query, lanes int) (Answer, error) {
	no := Answer{-1, nil}
	a, b, goal := q.Start, q.Alternate, q.Target
	_, _, _ = a, b, goal
	m := links(g, -1)
	legs, e := scatter(ctx, lanes, 2, func(c context.Context, i int) (int, error) {
		from, to := a, b
		if i == 1 {
			from, to = b, goal
		}
		d, e := distances(c, from, m, q.Limit)
		return d[to], e
	})
	if e != nil {
		return no, e
	}
	if legs[0] < 0 || legs[1] < 0 || max(legs[0], legs[1]) > q.Limit {
		return no, nil
	}
	return Answer{legs[0] + legs[1], legs}, nil
}
