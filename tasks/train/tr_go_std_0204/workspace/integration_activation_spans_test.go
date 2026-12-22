package activationspans

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestActivationSpansAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"same tick", "2 activate A\n2 deactivate A\n2 end", "A#1:2..2"}, {"nested closure", "1 activate a\n2 activate a\n3 deactivate a\n5 end", "a#1:1..5,a#2:2..3"}, {"interleaved lines", "1 activate a\n2 activate b\n3 deactivate a\n4 end", "a#1:1..3,b#1:2..4"}, {"no spans", "0 end", ""}, {"independent closures with equal timestamp", "0 activate Q\n0 activate Q\n0 activate R\n0 deactivate Q\n1 end", "Q#1:0..1,Q#2:0..0,R#1:0..1"}, {"third nested bar survives two early deactivations", "1 activate a\n2 activate a\n3 activate a\n4 deactivate a\n5 deactivate a\n8 end", "a#1:1..8,a#2:2..5,a#3:3..4"}, {"idle section before first call", "710 activate reader\n801 end", "reader#1:710..801"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := ActivationSpans(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := ActivationSpans("2 deactivate a\n6 end")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := ActivationSpans(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
