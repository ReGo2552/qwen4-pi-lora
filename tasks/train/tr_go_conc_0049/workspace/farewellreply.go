package farewellreply

import (
	"context"
)

func (d *Desk) Ask(ctx context.Context, n int) (int, error) {
	s := slip{n, make(chan int)}
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case d.queue <- s:
	}
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case x := <-s.reply:
		return x, nil
	}
}
