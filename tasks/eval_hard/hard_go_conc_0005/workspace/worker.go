package printlane

import (
	"context"
	"io"
)

func (b *Board) pick() int {
	hi, lo := -1, -1
	for i, j := range b.jobs {
		if _, held := b.busy[j.Key]; held {
			break
		}
		if j.Urgent && hi < 0 {
			hi = i
		}
		if !j.Urgent && lo < 0 {
			lo = i
		}
	}
	if lo >= 0 && (hi < 0 || b.streak > b.burst) {
		return lo
	}
	return hi
}
func (b *Board) Take(ctx context.Context) (*Claim, error) {
	for {
		b.mu.Lock()
		if e := ctx.Err(); e != nil {
			b.mu.Unlock()
			return nil, e
		}
		i := b.pick()
		if i >= 0 {
			j := b.jobs[i]
			b.jobs = append(b.jobs[:i], b.jobs[i+1:]...)
			b.busy[j.Key] = j.ID
			if j.Urgent {
				b.streak = min(b.burst, b.streak+1)
			} else {
				b.streak = 0
			}
			b.mu.Unlock()
			return &Claim{Job: j, s: b}, nil
		}
		if b.sealed {
			b.mu.Unlock()
			return nil, io.EOF
		}
		w := b.changed
		b.mu.Unlock()
		select {
		case <-w:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}
