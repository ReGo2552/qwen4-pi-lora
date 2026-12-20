package mutecue

import (
	"context"
	"testing"
	"time"
)

func hiddenReceive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	select {
	case v, ok := <-ch:
		if !ok {
			t.Fatal("channel closed before a value arrived")
		}
		return v
	case <-timer.C:
		t.Fatal("no reply before watchdog")
	}
	var zero T
	return zero
}
func hiddenEnded(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	select {
	case <-ch:
	case <-timer.C:
		t.Fatal("operation stalled")
	}
}

func TestDeepMuteAndBlockedSpeaker(t *testing.T) {
	seed := make(chan Cue, 5)
	for _, v := range []Cue{{Mute, 0}, {Sample, 88}, {Live, 0}, {Sample, 7}} {
		seed <- v
	}
	close(seed)
	heard := make(chan int, 5)
	if e := Booth(context.Background(), seed, heard); e != nil || len(heard) != 1 || <-heard != 7 {
		t.Fatalf("muted sample was heard: %v", e)
	}
	ctx, stop := context.WithCancel(context.Background())
	in := make(chan Cue)
	out := make(chan int)
	e := make(chan error, 1)
	go func() { e <- Booth(ctx, in, out) }()
	in <- Cue{Mute, 1}
	in <- Cue{Mute, 2}
	in <- Cue{Sample, 99}
	in <- Cue{Live, 0}
	in <- Cue{Sample, 5}
	if hiddenReceive(t, out) != 5 {
		t.Fatal("mute leaked")
	}
	in <- Cue{Sample, 7}
	stop()
	if hiddenReceive(t, e) != context.Canceled {
		t.Fatal("stuck speaker")
	}
}
