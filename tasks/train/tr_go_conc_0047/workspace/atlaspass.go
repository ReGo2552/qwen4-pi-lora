package atlaspass

import (
	"context"
)

func Run(ctx context.Context, pages <-chan Page, consume Consume) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case p, ok := <-pages:
			if !ok {
				return nil
			}
			err := consume(p)
			if err != nil {
				return err
			}
			closing := p.Close()
			if closing != nil {
				return closing
			}
		}
	}
}
