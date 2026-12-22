package reeddelays

import (
	"context"
	"slices"
)

func Resolve(ctx context.Context, b Book, lanes int, hook Observer) ([]uint16, error) {
	if e := b.Validate(); e != nil {
		return nil, e
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	state := append([]uint16(nil), b.Options...)
	inc := make([][]int, len(state))
	for id, e := range b.Links {
		inc[e.Left] = append(inc[e.Left], id)
		if e.Right != e.Left {
			inc[e.Right] = append(inc[e.Right], id)
		}
	}
	for {
		next := append([]uint16(nil), state...)
		err := parallel(ctx, lanes, len(state), func(c context.Context, v int) error {
			allowed := state[v]
			for _, id := range inc[v] {
				e := b.Links[id]
				if err := visit(c, hook, id); err != nil {
					return err
				}
				p := narrow(e, state[e.Left], state[e.Right])
				if v == e.Left {
					allowed &= p.left
				}
				if v == e.Right {
					allowed &= p.left
				}
			}
			next[v] = allowed
			return nil
		})
		if err != nil {
			return nil, err
		}
		if slices.Equal(next, state) {
			return next, nil
		}
		state = next
	}
}
