package printjobs

import (
	"testing"
)

func TestHighestPriority(t *testing.T) {
	q := New()
	q.Offer("monthly", 1)
	q.Offer("proof", 5)
	v, ok := q.Next()
	if !ok || v != (Job{"proof", 5}) || q.Len() != 1 || !q.Cancel("monthly") {
		t.Fatal(v, ok, q.Len())
	}
}
