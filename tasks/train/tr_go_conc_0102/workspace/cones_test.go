package firingband

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRedundantConeIsNotASecondWitness(t *testing.T) {
	c := NewCones()
	c.Post(9, 8)
	c.Post(9, 8)
	ctx, stop := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer stop()
	if _, e := c.Witness(ctx, 5); !errors.Is(e, context.DeadlineExceeded) {
		t.Fatal("one cone corroborated itself")
	}
	c.Post(3, 8)
	if n, e := c.Witness(context.Background(), 5); e != nil || n != 8 {
		t.Fatalf("two witnesses %d %v", n, e)
	}
}
