package sampleballot

import (
	"context"
)

type Card struct {
	Image int
	Reply chan bool
}

var pollBoard = showSample

func Poll(ctx context.Context, images []int, board chan<- Card) (int, error) {
	return pollBoard(ctx, images, board)
}

// The no-vote sample display shows the first image and does not count replies.
func showSample(ctx context.Context, images []int, board chan<- Card) (int, error) {
	if len(images) == 0 {
		return 0, nil
	}
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case board <- Card{Image: images[0], Reply: make(chan bool, 1)}:
		return 0, nil
	}
}
