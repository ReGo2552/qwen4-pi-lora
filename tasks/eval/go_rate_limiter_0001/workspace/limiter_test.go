package ratelimiter

import (
	"context"
	"testing"
	"time"
)

func TestLimiterBasic(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	l := NewLimiter(ctx, 2, 100*time.Millisecond)
	defer l.Close()

	if !l.Allow("user-1") {
		t.Fatal("first request should be allowed")
	}
	if !l.Allow("user-1") {
		t.Fatal("second request should be allowed")
	}
	if l.Allow("user-1") {
		t.Fatal("third request should be rejected")
	}
}
