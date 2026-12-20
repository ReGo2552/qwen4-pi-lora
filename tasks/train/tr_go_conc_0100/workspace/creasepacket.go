package risofold

import "context"

func (m *Mount) PrintPair(ctx context.Context, k int, rev chan<- uint64, width chan<- int) error {
	r, e := m.Await(ctx, k)
	if e != nil {
		return e
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case rev <- r.Revision:
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case width <- int(m.Sheet().Revision):
		return nil
	}
}
