package registerfork

import "context"

func assess(ctx context.Context, g Edges, q Query, lanes int) (Answer, error) {
	no := Answer{-1, nil}
	a, b, goal := q.Start, q.Alternate, q.Target
	_, _, _ = a, b, goal
	type spot struct{ node, owner int }
	front := []spot{{a, 0}, {b, 1}}
	seen := map[spot]bool{front[0]: true, front[1]: true}
	for back := 0; back <= q.Limit; back++ {
		var reached [2]bool
		for _, p := range front {
			if p.node == goal {
				reached[p.owner] = true
			}
		}
		var winners []int
		for k, yes := range reached {
			if yes {
				winners = append(winners, k)
			}
		}
		if len(winners) > 0 {
			return Answer{back, winners}, nil
		}
		children, e := scatter(ctx, lanes, len(front), func(c context.Context, k int) ([]spot, error) {
			p := front[k]
			var r []spot
			for _, v := range g[p.node] {
				if v >= 0 {
					r = append(r, spot{v, 0})
				}
			}
			return r, nil
		})
		if e != nil {
			return no, e
		}
		front = nil
		for _, part := range children {
			for _, p := range part {
				if !seen[p] {
					seen[p] = true
					front = append(front, p)
				}
			}
		}
	}
	return no, nil
}
