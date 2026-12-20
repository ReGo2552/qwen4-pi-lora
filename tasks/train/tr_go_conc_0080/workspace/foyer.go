package ticketmatrix

import "context"

// Gate is one turnstile shared by the ticket windows. Return its token even when no path opens.
type Gate struct{ token chan struct{} }

func NewGate() *Gate { g := &Gate{make(chan struct{}, 1)}; g.token <- struct{}{}; return g }
func (g *Gate) Guide(ctx context.Context, m *Mount, k int, walk func(Reading)) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-g.token:
	}
	r, err := m.Await(ctx, k)
	if err != nil {
		return err
	}
	walk(r)
	g.token <- struct{}{}
	return nil
}
