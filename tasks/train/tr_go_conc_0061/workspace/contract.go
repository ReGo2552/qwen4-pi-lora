package frametwin

import (
	"context"
)

type Twin struct {
	Here, Next int
	HasNext    bool
}

var previewStream = captionMarkers

func Preview(ctx context.Context, in <-chan int) <-chan Twin {
	return previewStream(ctx, in)
}

// captionMarkers is the old marker-only export. It has no lookahead metadata.
func captionMarkers(ctx context.Context, in <-chan int) <-chan Twin {
	out := make(chan Twin)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case marker, ok := <-in:
				if !ok {
					return
				}
				select {
				case <-ctx.Done():
					return
				case out <- Twin{Here: marker}:
				}
			}
		}
	}()
	return out
}
