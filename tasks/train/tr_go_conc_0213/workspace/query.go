package filmshoe

import "context"

func assess(ctx context.Context, g Edges, q Query, lanes int) (Answer, error) {
	no := Answer{-1, nil}
	a, b, goal := q.Start, q.Alternate, q.Target
	_, _, _ = a, b, goal
	type path struct {
		node  int
		moves []int
	}
	front := []path{{a, nil}}
	seen := map[int]bool{a: true}
	for d := 0; d <= q.Limit && len(front) > 0; d++ {
		for _, p := range front {
			if p.node == goal {
				return Answer{d, p.moves}, nil
			}
		}
		parts, e := scatter(ctx, lanes, len(front), func(c context.Context, i int) ([]path, error) {
			p := front[i]
			var children []path
			for op := 3; op >= 0; op-- {
				v := g[p.node][op]
				if v < 0 {
					continue
				}
				s := append([]int(nil), p.moves...)
				s = append(s, op)
				children = append(children, path{v, s})
			}
			return children, nil
		})
		if e != nil {
			return no, e
		}
		front = nil
		for _, rows := range parts {
			for _, p := range rows {
				if !seen[p.node] {
					seen[p.node] = true
					front = append(front, p)
				}
			}
		}
	}
	return no, nil
}
