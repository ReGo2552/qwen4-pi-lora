package sheetpipe

import (
	"context"
	"sync"
)

type Render func(context.Context, int) (string, error)
type Emit func(int, string) error
type result struct {
	id   int
	text string
	err  error
}
type stage struct {
	ctx  context.Context
	wg   sync.WaitGroup
	done chan result
	fn   Render
}

func (s *stage) start(id int) {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		v, e := s.fn(s.ctx, id)
		select {
		case s.done <- result{id, v, e}:
		case <-s.ctx.Done():
		}
	}()
}
