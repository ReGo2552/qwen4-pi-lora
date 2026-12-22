package shutterquart

import "context"

func assess(ctx context.Context, g Edges, q Query, lanes int) (Answer, error) {
	no := Answer{-1, nil}
	a, b, goal := q.Start, q.Alternate, q.Target
	_, _, _ = a, b, goal
	front := []int{a}
	seen := map[[2]int]bool{{a, 0}: true}
	for d := 0; d <= q.Limit; d++ {
		if d%2 == 0 && contains(front, goal) {
			return Answer{d, []int{goal}}, nil
		}
		var next []int
		for _, v := range front {
			for _, n := range g[v] {
				k := [2]int{n, 0}
				if n >= 0 && !seen[k] {
					seen[k] = true
					next = append(next, n)
				}
			}
		}
		front = next
	}
	return no, nil
}
