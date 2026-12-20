package clampboard

import (
	"context"
)

func With(ctx context.Context, a, b Clamp, f func(int, int) error) error {
	if a == b {
		return ErrIdentical
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var x, y int
	select {
	case <-ctx.Done():
		return ctx.Err()
	case x = <-a:
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case y = <-b:
	}
	defer func() { a <- x }()
	defer func() { b <- y }()
	return f(x, y)
}
