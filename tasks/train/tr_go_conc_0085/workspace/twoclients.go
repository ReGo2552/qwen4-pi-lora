package proofsieve

import "context"

// A combined proof requires both the client and the sheet supervisor to remain connected.
func (m *Mount) PairReview(client, supervisor context.Context, k int) (Reading, error) {
	ctx, stop := context.WithCancelCause(client)
	defer stop(nil)
	release := context.AfterFunc(supervisor, func() { stop(context.Cause(supervisor)) })
	defer release()
	if supervisor.Err() != nil {
		stop(context.Cause(supervisor))
	}
	r, e := m.Await(ctx, k)
	if e != nil {
		return Reading{}, client.Err()
	}
	return r, nil
}
