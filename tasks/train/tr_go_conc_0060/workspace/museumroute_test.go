package museumroute

import (
	"context"
	"errors"
	"testing"
)

func TestCancelAfterReading(t *testing.T) {
	src := make(chan Stop)
	ctx, halt := context.WithCancelCause(context.Background())
	res := make(chan error, 1)
	go func() { res <- Transfer(ctx, src, nil) }()
	src <- Stop{2, "west"}
	why := errors.New("hall closed")
	halt(why)
	if e := receiveWithin(t, res); e != why {
		t.Fatal(e)
	}
}
