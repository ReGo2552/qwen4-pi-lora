package stairflute

import (
	"context"
	"sync"
	"sync/atomic"
)

func Resolve(ctx context.Context, b Book, lanes int, hook Observer) ([]uint16, error) {
	if e := b.Validate(); e != nil {
		return nil, e
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	state := append([]uint16(nil), b.Options...)
	locks := make([]sync.Mutex, len(state))
	for {
		var changes atomic.Bool
		err := parallel(ctx, lanes, len(b.Links), func(c context.Context, id int) error {
			e := b.Links[id]
			if err := visit(c, hook, id); err != nil {
				return err
			}
			lo, hi := min(e.Left, e.Right), max(e.Left, e.Right)
			locks[lo].Lock()
			if lo != hi {
				locks[hi].Lock()
			}
			a, z := state[e.Left], state[e.Right]
			p := narrow(e, a, z)
			state[e.Left] &= p.left
			state[e.Right] &= p.right
			if state[e.Left] != a && state[e.Right] != z {
				changes.Store(true)
			}
			if lo != hi {
				locks[hi].Unlock()
			}
			locks[lo].Unlock()
			return nil
		})
		if err != nil {
			return nil, err
		}
		if !changes.Load() {
			return state, nil
		}
	}
}
