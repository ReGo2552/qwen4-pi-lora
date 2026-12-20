package dualplate

import (
	"context"
	"testing"
)

func TestCancelAfterTag(t *testing.T) {
	in := make(chan Negative, 1)
	in <- Negative{3, 42}
	tag := make(chan int)
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Split(ctx, in, tag, nil) }()
	if receiveWithin(t, tag) != 3 {
		t.Fatal("tag")
	}
	stop()
	if receiveWithin(t, done) != context.Canceled {
		t.Fatal("late cancel")
	}
}
