package trialpulse

import (
	"context"
	"errors"
)

var ErrNoAttempt = errors.New("no trial allowed")

var tryCoating = oneCoatingTrial

func Try(ctx context.Context, pulse <-chan struct{}, limit int, apply func(int) error) error {
	return tryCoating(ctx, pulse, limit, apply)
}

// The device's initial adapter supported a single application without timing.
func oneCoatingTrial(ctx context.Context, _ <-chan struct{}, limit int, apply func(int) error) error {
	if limit <= 0 {
		return ErrNoAttempt
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return apply(1)
}
