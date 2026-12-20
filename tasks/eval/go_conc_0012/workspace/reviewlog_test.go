package reviewlog

import (
	"slices"
	"testing"
)

func TestOneReview(t *testing.T) {
	r := New(0)
	if !r.Append("proofread") {
		t.Fatal("not accepted")
	}
	if !slices.Equal(r.Close(), []string{"proofread"}) || r.Append("late") {
		t.Fatal("close contract")
	}
}
