package sightturn

import "testing"

func TestBackfillInvalidatesTheEntireRightSide(t *testing.T) {
	h := NewHistory()
	for _, cut := range []int{2, 6, 9} {
		h.At(cut)
	}
	a := Event{Writer: 3, No: 1, Beat: 4, Lane: 1, Kind: 0}
	b := Event{Writer: 3, No: 2, Beat: 6, Lane: 2, Kind: 1, Value: 8}
	_ = h.Take(b)
	_ = h.Take(a)
	_ = h.Take(a)
	for _, cut := range []int{9, 6, 2, 9, 2} {
		h.At(cut)
	}
	if h.Stats() != 5 || h.At(9)[1] != 8 {
		t.Fatalf("stale or overinvalidated historical view %d / %v", h.Stats(), h.At(9))
	}
}
