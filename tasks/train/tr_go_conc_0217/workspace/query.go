package counterdrum

import "context"

func assess(ctx context.Context, g Edges, q Query, lanes int) (Answer, error) {
	no := Answer{-1, nil}
	a, b, goal := q.Start, q.Alternate, q.Target
	_, _, _ = a, b, goal
	all, e := distances(ctx, a, links(g, -1), q.Limit)
	if e != nil {
		return no, e
	}
	if all[goal] < 0 {
		return no, nil
	}
	result, e := scatter(ctx, lanes, 4, func(c context.Context, disabled int) (int, error) {
		mapOfLinks := links(g, (disabled+1)%4)
		d, err := distances(c, a, mapOfLinks, q.Limit)
		return d[goal], err
	})
	if e != nil {
		return no, e
	}
	return Answer{all[goal], result}, nil
}
