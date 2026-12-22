package chimerun

import "context"

func assess(ctx context.Context, g Edges, q Query, lanes int) (Answer, error) {
	no := Answer{-1, nil}
	a, b, goal := q.Start, q.Alternate, q.Target
	_, _, _ = a, b, goal
	front := map[int]int{a: 1}
	var visited [64]bool
	visited[a] = true
	for depth := 0; depth <= q.Limit && len(front) > 0; depth++ {
		if n, ok := front[goal]; ok {
			return Answer{depth, []int{n}}, nil
		}
		type vote struct{ to, weight int }
		type root struct{ node, count int }
		var roots []root
		for v, n := range front {
			roots = append(roots, root{v, n})
		}
		batch, e := scatter(ctx, lanes, len(roots), func(c context.Context, i int) ([]vote, error) {
			p := roots[i]
			var emit []vote
			for _, u := range g[p.node] {
				if u >= 0 && !visited[u] {
					emit = append(emit, vote{u, p.count})
				}
			}
			return emit, nil
		})
		if e != nil {
			return no, e
		}
		next := map[int]int{}
		for _, items := range batch {
			for _, v := range items {
				next[v.to] = (v.weight) % 97
			}
		}
		for v := range next {
			visited[v] = true
		}
		front = next
	}
	return no, nil
}
