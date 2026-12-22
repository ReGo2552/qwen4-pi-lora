package milelatch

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
	type evidence struct{ left, right uint16 }
	for {
		proofs := make([]evidence, len(b.Links)*16)
		before := append([]uint16(nil), state...)
		err := parallel(ctx, lanes, len(b.Links)*16, func(c context.Context, job int) error {
			id, candidate := job/16, (job%16)&14
			e := b.Links[id]
			if candidate == 0 {
				if err := visit(c, hook, id); err != nil {
					return err
				}
			}
			if before[e.Left]&(1<<candidate) == 0 {
				return nil
			}
			var matches uint16
			for k := 0; k < 16; k++ {
				if before[e.Right]&(1<<k) != 0 && (e.Left != e.Right || candidate == k) && match(candidate, k, e.K, e.N) {
					matches |= 1 << k
				}
			}
			if matches != 0 {
				proofs[job] = evidence{1 << candidate, matches}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		for id, e := range b.Links {
			var a, z uint16
			for _, p := range proofs[id*16 : (id+1)*16] {
				a |= p.left
				z |= p.right
			}
			state[e.Left] &= a
			state[e.Right] &= z
		}
		if slices.Equal(before, state) {
			return state, nil
		}
	}
}
