package panelvote

import (
	"context"
	"sync"
)

type Member func(context.Context) (string, error)

func Agree(ctx context.Context, need int, panel []Member) (string, error) {
	if need < 1 || need > len(panel) {
		return "", ErrThreshold
	}
	if e := ctx.Err(); e != nil {
		return "", e
	}
	work, stop := context.WithCancel(ctx)
	var wg sync.WaitGroup
	defer func() { stop() }()
	answers := make(chan vote, len(panel))
	for _, viewer := range panel {
		wg.Add(1)
		go func(m Member) {
			defer wg.Done()
			s, e := m(work)
			select {
			case answers <- vote{s, e}:
			case <-work.Done():
			}
		}(viewer)
	}
	t := tally{remaining: len(panel), need: need, counts: map[string]int{}}
	for {
		if e := ctx.Err(); e != nil {
			return "", e
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case v := <-answers:
			if e := ctx.Err(); e != nil {
				return "", e
			}
			if done, key, e := t.record(v); done {
				return key, e
			}
		}
	}
}
