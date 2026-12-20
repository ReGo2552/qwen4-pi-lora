package risofold

import (
	"context"
	"testing"
)

func TestCreasePrinterUsesMeasuredWidth(t *testing.T) {
	m := New()
	m.Patch(opening...)
	rev := m.Patch(finishing)
	if _, ok := m.Try(inquiry); !ok {
		t.Fatal("published shape still unavailable")
	}
	a := make(chan uint64, 1)
	b := make(chan int, 1)
	if e := m.PrintPair(context.Background(), inquiry, a, b); e != nil {
		t.Fatal(e)
	}
	if x, y := <-a, <-b; x != rev || y != answer {
		t.Fatalf("mixed packet (%v,%v)", x, y)
	}
}
