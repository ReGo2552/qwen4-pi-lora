package wipepad

import (
	"context"
)

func (p *Pad) With(ctx context.Context, use func([]byte) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	var b []byte
	select {
	case b = <-p.idle:
	case <-ctx.Done():
		return ctx.Err()
	}
	err := use(b)
	clear(b)
	p.idle <- b
	return err
}
