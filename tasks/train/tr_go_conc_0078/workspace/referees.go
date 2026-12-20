package ringreferral

import "context"

// Recheck calls a desk assessor without freezing updates. A superseded assessment cannot publish.
func (m *Mount) Recheck(ctx context.Context, k int, assess func(Reading) Mark) (bool, error) {
	r, err := m.Await(ctx, k)
	if err != nil {
		return false, err
	}
	mark := assess(r)
	if err := ctx.Err(); err != nil {
		return false, err
	}
	m.Patch(mark)
	return true, nil
}
