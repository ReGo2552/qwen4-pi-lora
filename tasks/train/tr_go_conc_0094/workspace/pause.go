package letterbouts

import "context"

func (m *Mount) BeforeType(ctx context.Context, gate <-chan struct{}, k int) (Reading, bool, error) {
	select {
	case <-ctx.Done():
		return Reading{}, false, ctx.Err()
	case <-gate:
	}
	if e := ctx.Err(); e != nil {
		return Reading{}, false, e
	}
	r, ok := m.Try(k)
	return r, !ok, nil
}
