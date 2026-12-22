package cardaperture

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
	cards := make([][16]uint16, len(b.Links))
	err := parallel(ctx, lanes, len(cards), func(c context.Context, id int) error {
		e := b.Links[id]
		if err := visit(c, hook, id); err != nil {
			return err
		}
		for a := 0; a < 16; a++ {
			for z := 0; z < 16; z++ {
				if (e.Left != e.Right || a == z) && match(a, z, e.K, e.N) {
					cards[id][a] |= 1 << z
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		any := false
		for id, e := range b.Links {
			src, dst := state[e.Left], state[e.Right]
			var left, right uint16
			for a := 0; a < 16; a++ {
				if src&(1<<a) == 0 {
					continue
				}
				valid := cards[id][a] & dst
				if valid != 0 {
					left |= 1 << a
					right = valid
				}
			}
			if left != src || right != dst {
				any = true
			}
			state[e.Left] &= left
			state[e.Right] &= right
		}
		if !any {
			return state, nil
		}
	}
}
