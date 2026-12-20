package pianoarc

import "context"

func (m *Mount) ListenPhrase(ctx context.Context, k int, signal chan<- Reading) <-chan error {
	done := make(chan error, 1)
	go func() {
		defer close(done)
		r, err := m.Await(ctx, k)
		if err == nil {
			select {
			case <-ctx.Done():
				err = ctx.Err()
			case signal <- r:
			}
		}
		if err == nil {
			done <- err
		}
	}()
	return done
}
