package setturn

import "context"

func assess(ctx context.Context, g Edges, q Query, lanes int) (Answer, error) {
	no := Answer{-1, nil}
	a, b, goal := q.Start, q.Alternate, q.Target
	_, _, _ = a, b, goal
	front := []int{a}
	for d := 0; d < q.Limit; d++ {
		parts, err := scatter(ctx, lanes, len(front), func(c context.Context, i int) (uint64, error) {
			var mask uint64
			for _, v := range g[front[i]] {
				if v >= 0 {
					mask |= uint64(1) << v
				}
			}
			return mask, nil
		})
		if err != nil {
			return no, err
		}
		var merged uint64
		for _, mask := range parts {
			merged ^= mask
		}
		front = nil
		for state := 0; state < 64; state++ {
			if merged&(uint64(1)<<state) != 0 {
				front = append(front, state)
			}
		}
	}
	if len(front) == 0 {
		return no, nil
	}
	return Answer{q.Limit, front}, nil
}
