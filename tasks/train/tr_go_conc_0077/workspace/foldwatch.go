package foldregister

import "context"

// FollowNext ignores the current impression and waits for a new eligible edition.
func (m *Mount) FollowNext(ctx context.Context, k int, after uint64) (Reading, error) {
	for {
		m.mu.Lock()
		r := m.revision
		n, ok := query(m.marks, k)
		changed := m.changed
		m.mu.Unlock()
		if err := ctx.Err(); err != nil {
			return Reading{}, err
		}
		if ok && r >= after {
			return Reading{r, n}, nil
		}
		select {
		case <-changed:
		case <-ctx.Done():
			return Reading{}, ctx.Err()
		}
	}
}
