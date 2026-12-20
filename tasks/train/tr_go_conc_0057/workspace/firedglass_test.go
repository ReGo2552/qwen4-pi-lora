package firedglass

import (
	"testing"
)

func TestOvershoot(t *testing.T) {
	r := New(3)
	r.Record(2)
	r.Record(5)
	if r.Left() != 0 {
		t.Fatal(r.Left())
	}
	endedWithin(t, r.Done())
	r.Record(10)
}
