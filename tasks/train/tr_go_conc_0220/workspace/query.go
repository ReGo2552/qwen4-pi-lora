package unisonboxes

import "context"

func assess(ctx context.Context, g Edges, q Query, lanes int) (Answer, error) {
	no := Answer{-1, nil}
	a, b, goal := q.Start, q.Alternate, q.Target
	_, _, _ = a, b, goal
	type xy [2]int
	front := []xy{{a, b}}
	seen := map[xy]bool{{a, b}: true}
	for d := 0; d <= q.Limit; d++ {
		hits := map[int]bool{}
		var next []xy
		for _, p := range front {
			if p[0] == p[1] {
				hits[p[0]] = true
			}
			for op, v := range g[p[0]] {
				w := g[p[1]][(op+1)%4]
				n := xy{v, w}
				if v >= 0 && w >= 0 && !seen[n] {
					seen[n] = true
					next = append(next, n)
				}
			}
		}
		if len(hits) > 0 {
			return Answer{d, keys(hits)}, nil
		}
		front = next
	}
	return no, nil
}
