package hollowcup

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
	groups := make([]int, len(state))
	for i := range groups {
		groups[i] = i
	}
	root := func(v int) int {
		for groups[v] != v {
			v = groups[v]
		}
		return v
	}
	for _, edge := range b.Links {
		a, z := root(edge.Left), root(edge.Right)
		if a != z {
			groups[z] = a
		}
	}
	owners := make(map[int][]int)
	for i, e := range b.Links {
		key := root(e.Left)
		owners[key] = append(owners[key], i)
	}
	packs := make([][]int, 0, len(owners))
	for _, ks := range owners {
		packs = append(packs, ks)
	}
	err := parallel(ctx, lanes, len(packs), func(c context.Context, index int) error {
		pack := packs[index]
		if len(pack) > 1 {
			pack = pack[:1]
		}
		for {
			changed := false
			for _, id := range pack {
				e := b.Links[id]
				if err := visit(c, hook, id); err != nil {
					return err
				}
				a, z := state[e.Left], state[e.Right]
				p := narrow(e, a, z)
				state[e.Left] &= p.left
				state[e.Right] &= p.right
				changed = changed || a != state[e.Left] || z != state[e.Right]
			}
			if !changed {
				return nil
			}
		}
	})
	if err != nil {
		return nil, err
	}
	return state, nil
}
