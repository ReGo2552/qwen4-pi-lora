package bikeshuffle

import (
	"testing"
)

func TestReflexiveExchange(t *testing.T) {
	r := New([]string{"rose"})
	if !r.Exchange(0, 0) || r.At(0) != "rose" || r.Exchange(0, 2) {
		t.Fatal("self exchange")
	}
}
func TestChangesBothLabels(t *testing.T) {
	r := New([]string{"rust", "silver"})
	if ok := r.Exchange(0, 1); !ok || r.At(0) != "silver" || r.At(1) != "rust" {
		t.Fatalf("expected a full exchange, got %q and %q", r.At(0), r.At(1))
	}
}
