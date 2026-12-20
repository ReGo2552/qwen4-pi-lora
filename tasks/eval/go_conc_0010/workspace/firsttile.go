package firsttile

import (
	"context"
	"errors"
)

type Reader func(context.Context) (string, error)

var ErrUnavailable = errors.New("no usable tile")

type answer struct {
	data string
	err  error
}

func Fetch(parent context.Context, readers []Reader) (string, error) {
	if err := parent.Err(); err != nil {
		return "", err
	}
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	results := make(chan answer, len(readers))
	for _, fn := range readers {
		go func(read Reader) { s, e := read(ctx); results <- answer{s, e} }(fn)
	}
	for range readers {
		select {
		case <-parent.Done():
			return "", parent.Err()
		case r := <-results:
			if err := parent.Err(); err != nil {
				return "", err
			}
			if r.err != nil {
				return "", r.err
			}
			return r.data, nil
		}
	}
	if err := parent.Err(); err != nil {
		return "", err
	}
	return "", ErrUnavailable
}
