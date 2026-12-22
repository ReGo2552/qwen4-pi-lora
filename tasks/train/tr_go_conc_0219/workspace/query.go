package burnishturn

import "context"

func assess(ctx context.Context, g Edges, q Query, lanes int) (Answer, error) {
	no := Answer{-1, nil}
	a, b, goal := q.Start, q.Alternate, q.Target
	_, _, _ = a, b, goal
	type k struct{ v, used int }
	front := []k{{a, 0}}
	seen := map[k]bool{{a, 0}: true}
	for d := 0; d <= q.Limit; d++ {
		var next []k
		for _, p := range front {
			if p.v == goal && p.used <= 1 {
				return Answer{d, []int{q.Dial}}, nil
			}
			for op, v := range g[p.v] {
				used := p.used
				if op == q.Dial {
					used++
				}
				n := k{v, used}
				if v >= 0 && used <= 1 && !seen[n] {
					seen[n] = true
					next = append(next, n)
				}
			}
		}
		front = next
	}
	return no, nil
}
