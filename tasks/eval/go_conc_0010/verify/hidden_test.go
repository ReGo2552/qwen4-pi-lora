package firsttile

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestAllSourcesFail(t *testing.T) {
	bad := func(context.Context) (string, error) { return "", errors.New("mirror offline") }
	if _, e := Fetch(context.Background(), []Reader{bad, bad, bad}); !errors.Is(e, ErrUnavailable) {
		t.Fatalf("mixed mirror failure must return ErrUnavailable, got %v", e)
	}
}
func TestCancelLosersAfterSuccess(t *testing.T) {
	started := make(chan struct{})
	stopped := make(chan struct{})
	slow := func(c context.Context) (string, error) {
		close(started)
		<-c.Done()
		close(stopped)
		return "", c.Err()
	}
	good := func(c context.Context) (string, error) {
		select {
		case <-started:
			return "preview", nil
		case <-c.Done():
			return "", c.Err()
		}
	}
	ctx, c := context.WithTimeout(context.Background(), 2*time.Second)
	defer c()
	v, e := Fetch(ctx, []Reader{slow, good})
	if v != "preview" || e != nil {
		t.Fatal(v, e)
	}
	select {
	case <-stopped:
	case <-ctx.Done():
		t.Fatal("losing request not cancelled")
	}
}
func TestFailureIsNotWinner(t *testing.T) {
	bad := func(context.Context) (string, error) { return "", errors.New("retry elsewhere") }
	ok := func(context.Context) (string, error) { return "tile-3", nil }
	for range 25 {
		if v, e := Fetch(context.Background(), []Reader{bad, ok}); e != nil || v != "tile-3" {
			t.Fatal(v, e)
		}
	}
}
