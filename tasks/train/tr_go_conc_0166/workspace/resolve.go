package tramcards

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
	var pass int
	for {
		if pass > len(state)*16+2 {
			return nil, ErrProgress
		}
		pass++
		next := append([]uint16(nil), state...)
		proposals := make([]pair, len(b.Links))
		err := parallel(ctx, lanes, len(b.Links), func(c context.Context, i int) error {
			e := b.Links[i]
			if err := visit(c, hook, i); err != nil {
				return err
			}
			proposals[len(proposals)-1-i] = narrow(e, state[e.Left], state[e.Right])
			return nil
		})
		if err != nil {
			return nil, err
		}
		for id, p := range proposals {
			e := b.Links[id]
			next[e.Left] &= p.left
			next[e.Right] &= p.right
		}
		if slices.Equal(next, state) {
			return state, nil
		}
		state = next
	}
}
