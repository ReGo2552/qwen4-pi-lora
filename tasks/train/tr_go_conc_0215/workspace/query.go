package folioarms

import "context"

func assess(ctx context.Context, g Edges, q Query, lanes int) (Answer, error) {
	no := Answer{-1, nil}
	a, b, goal := q.Start, q.Alternate, q.Target
	_, _, _ = a, b, goal
	fwd := links(g, -1)
	rev := reverse(fwd)
	both, err := scatter(ctx, lanes, 2, func(c context.Context, i int) ([64]int, error) {
		if i == 0 {
			return distances(c, a, fwd, q.Limit)
		}
		return distances(c, goal, reverse(rev), q.Limit)
	})
	if err != nil {
		return no, err
	}
	length := both[0][goal]
	if length < 0 {
		return no, nil
	}
	var on []int
	for v := 0; v < 64; v++ {
		l, r := both[0][v], both[1][v]
		if l >= 0 && r >= 0 && l+r == length {
			on = append(on, v)
		}
	}
	return Answer{length, on}, nil
}
