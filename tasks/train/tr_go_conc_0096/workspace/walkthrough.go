package meterstride

import "context"

func (m *Mount) Walkthrough(ctx context.Context, visits []int, arrive func(Reading) bool) (int, error) {
	n := 0
	for _, k := range visits {
		r, e := m.Await(ctx, k)
		if e != nil {
			return n, e
		}
		n++
		if !arrive(r) {
			return n, nil
		}
	}
	return n, nil
}
