package booth

import (
	"context"
	"testing"
)

func TestOneVisit(t *testing.T) {
	f := NewFloor(2)
	p, err := f.Enter(context.Background())
	if p == nil || err != nil || f.Busy() != 1 {
		t.Fatal(p, err)
	}
	p.Leave()
	if f.Busy() != 0 {
		t.Fatal("still occupied")
	}
}
