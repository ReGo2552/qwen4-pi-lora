package reedstamp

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
	var racks [][]int
	var used []map[int]bool
	for id, e := range b.Links {
		rank := 0
		for rank < len(used) && (used[rank][e.Left] || used[rank][e.Right]) {
			rank++
		}
		if rank == len(used) {
			used = append(used, map[int]bool{})
			racks = append(racks, nil)
		}
		racks[rank] = append(racks[rank], id)
		used[rank][e.Left] = true
		used[rank][e.Right] = true
	}
	for {
		before := append([]uint16(nil), state...)
		for _, rack := range racks {
			err := parallel(ctx, lanes, len(rack), func(c context.Context, idx int) error {
				id := rack[idx]
				e := b.Links[id]
				if err := visit(c, hook, id); err != nil {
					return err
				}
				p := narrow(e, state[e.Left], state[e.Right])
				state[e.Left] &= p.left
				state[e.Right] &= p.right
				return nil
			})
			if err != nil {
				return nil, err
			}
		}
		if len(racks) > 1 || slices.Equal(before, state) {
			return state, nil
		}
	}
}
