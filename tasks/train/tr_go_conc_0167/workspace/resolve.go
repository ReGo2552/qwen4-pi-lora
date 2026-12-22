package fontstacks

import (
	"context"
)

func Resolve(ctx context.Context, b Book, lanes int, hook Observer) ([]uint16, error) {
	if e := b.Validate(); e != nil {
		return nil, e
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	state := append([]uint16(nil), b.Options...)
	pending := make([]int, len(b.Links))
	for i := range pending {
		pending[i] = i
	}
	for len(pending) > 0 {
		next := append([]uint16(nil), state...)
		q := make([]pair, len(pending))
		err := parallel(ctx, lanes, len(pending), func(c context.Context, i int) error {
			id := pending[i]
			e := b.Links[id]
			if err := visit(c, hook, id); err != nil {
				return err
			}
			q[i] = narrow(e, state[e.Left], state[e.Right])
			return nil
		})
		if err != nil {
			return nil, err
		}
		for k, p := range q {
			e := b.Links[pending[k]]
			next[e.Left] &= p.left
			next[e.Right] &= p.right
		}
		dirty := make([]bool, len(state))
		for v := range next {
			dirty[v] = state[v] != next[v]
		}
		pending = pending[:0]
		for i, e := range b.Links {
			if dirty[e.Left] && dirty[e.Right] {
				pending = append(pending, i)
			}
		}
		state = next
	}
	return state, nil
}
