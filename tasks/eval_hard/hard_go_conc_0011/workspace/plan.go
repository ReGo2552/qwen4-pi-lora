package sceneplan

import "errors"

var ErrPlan = errors.New("invalid scene dependencies")

type Plan map[string][]string
type graph struct {
	need  map[string]int
	after map[string][]string
	ready []string
}

func prepare(p Plan) (graph, error) {
	g := graph{need: map[string]int{}, after: map[string][]string{}}
	for key, deps := range p {
		seen := map[string]bool{}
		g.need[key] = 0
		for _, d := range deps {
			if _, ok := p[d]; !ok {
				return g, ErrPlan
			}
			if seen[d] {
				continue
			}
			seen[d] = true
			g.need[key]++
			g.after[d] = append(g.after[d], key)
		}
		if g.need[key] == 0 {
			g.ready = append(g.ready, key)
		}
	}
	copyNeed := map[string]int{}
	for k, v := range g.need {
		copyNeed[k] = v
	}
	q := append([]string(nil), g.ready...)
	count := 0
	for len(q) > 0 {
		k := q[0]
		q = q[1:]
		count++
		for _, other := range g.after[k] {
			copyNeed[other]--
			if copyNeed[other] == 0 {
				q = append(q, other)
			}
		}
	}
	if len(g.ready) == 0 && count != len(p) {
		return g, ErrPlan
	}
	return g, nil
}
