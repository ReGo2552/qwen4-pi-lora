package peakpress

import "context"

func Engrave(ctx context.Context, events <-chan Entry, press func(context.Context, int) error) (int, error) {
	ps := map[int]*Page{}
	n := 0
	for {
		select {
		case <-ctx.Done():
			return n, ctx.Err()
		case e, ok := <-events:
			if !ok {
				return n, nil
			}
			p := ps[e.Lane]
			if p == nil {
				p = new(Page)
				ps[e.Lane] = p
			}
			if e.Kind == "/" {
				delete(ps, e.Lane)
				continue
			}
			for _, peak := range p.Input(e.Kind, e.N) {
				n++
				if err := press(ctx, peak); err != nil {
					return n, err
				}
			}
		}
	}
}
