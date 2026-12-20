package mutecue

import (
	"context"
)

type Kind int

const (
	Sample Kind = iota
	Mute
	Live
)

type Cue struct {
	Kind  Kind
	Level int
}

var routeBooth = routeSamples

func Booth(ctx context.Context, in <-chan Cue, out chan<- int) error { return routeBooth(ctx, in, out) }

// Sample-only transport predates the booth's mute controls.
func routeSamples(ctx context.Context, in <-chan Cue, out chan<- int) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case cue, ok := <-in:
			if !ok {
				return nil
			}
			if cue.Kind != Sample {
				continue
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case out <- cue.Level:
			}
		}
	}
}
