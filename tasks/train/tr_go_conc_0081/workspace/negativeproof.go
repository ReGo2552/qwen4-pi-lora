package exposurepair

import "context"

// MatchDarkroom reports at most one exposure through a caller-owned proof channel.
func (m *Mount) MatchDarkroom(ctx context.Context, key int, out chan<- Reading) error {
	r, e := m.Await(ctx, key)
	if e != nil {
		return e
	}
	select {
	case out <- r:
		return nil
	case <-ctx.Done():
		return nil
	}
}
