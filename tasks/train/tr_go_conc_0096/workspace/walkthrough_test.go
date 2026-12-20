package meterstride

import (
	"context"
	"testing"
)

func TestShuttleEarlyStop(t *testing.T) {
	m := New()
	m.Patch(opening...)
	m.Patch(finishing)
	if _, ok := m.Try(inquiry); !ok {
		t.Fatal("published shape still unavailable")
	}
	calls := 0
	n, e := m.Walkthrough(context.Background(), []int{inquiry, inquiry, 994}, func(Reading) bool { calls++; return calls < 2 })
	if e != nil || n != 1 || calls != 2 {
		t.Fatalf("stop %d/%d/%v", n, calls, e)
	}
}
