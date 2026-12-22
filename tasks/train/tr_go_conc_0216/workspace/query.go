package frictiondial

import "context"

func assess(ctx context.Context, g Edges, q Query, lanes int) (Answer, error) {
	no := Answer{-1, nil}
	a, b, goal := q.Start, q.Alternate, q.Target
	_, _, _ = a, b, goal
	type pos struct{ node, last int }
	front := []pos{{a, 4}}
	seen := map[pos]bool{front[0]: true}
	for d := 0; d <= q.Limit && len(front) > 0; d++ {
		var ends [5]bool
		hit := false
		for _, p := range front {
			if p.node == goal {
				hit = true
				ends[p.last] = true
			}
		}
		if hit {
			var labels []int
			for k := 0; k < 4; k++ {
				if ends[k] {
					labels = append(labels, k)
				}
			}
			return Answer{d, labels}, nil
		}
		children, e := scatter(ctx, lanes, len(front), func(c context.Context, i int) ([]pos, error) {
			p := front[i]
			var z []pos
			for op, v := range g[p.node] {
				if v >= 0 {
					z = append(z, pos{v, op})
				}
			}
			return z, nil
		})
		if e != nil {
			return no, e
		}
		front = nil
		for _, row := range children {
			for _, n := range row {
				if !seen[n] {
					seen[n] = true
					front = append(front, n)
				}
			}
		}
	}
	return no, nil
}
