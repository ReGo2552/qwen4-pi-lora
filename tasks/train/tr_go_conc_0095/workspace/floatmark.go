package basincatch

import "context"

func (m *Mount) Sound(ctx context.Context, keys <-chan int, emit func(Reading)) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case k, ok := <-keys:
			if !ok {
				return nil
			}
			r, _ := m.Try(k)
			emit(r)
		}
	}
}
