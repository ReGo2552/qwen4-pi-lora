package farewellreply

import (
	"context"
)

type slip struct {
	number int
	reply  chan int
}
type Desk struct{ queue chan slip }

func New() *Desk { return &Desk{make(chan slip)} }
func (d *Desk) Serve(ctx context.Context, f func(int) int) {
	for {
		select {
		case <-ctx.Done():
			return
		case s := <-d.queue:
			s.reply <- f(s.number)
		}
	}
}
