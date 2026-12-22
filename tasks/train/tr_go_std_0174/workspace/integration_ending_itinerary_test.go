package endingitinerary

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestEndingItineraryAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"explicit repeat", "<score-partwise><part><measure number=\"4\"><barline><repeat direction=\"forward\"/></barline></measure><measure number=\"9\"><barline><repeat direction=\"backward\"/></barline></measure><measure number=\"20\"></measure></part></score-partwise>", "4 9 4 9 20"}, {"first and second", "<score-partwise><part><measure number=\"5\"></measure><measure number=\"7\"><barline><ending number=\"1\" type=\"start\"/></barline><barline><repeat direction=\"backward\"/></barline></measure><measure number=\"8\"><barline><ending number=\"2\" type=\"start\"/></barline></measure></part></score-partwise>", "5 7 5 8"}, {"no repeat", "<score-partwise><part><measure number=\"1\"></measure><measure number=\"2\"></measure></part></score-partwise>", "1 2"}, {"new repeat", "<score-partwise><part><measure number=\"1\"><barline><repeat direction=\"forward\"/></barline><barline><repeat direction=\"backward\"/></barline></measure><measure number=\"2\"><barline><repeat direction=\"forward\"/></barline><barline><repeat direction=\"backward\"/></barline></measure></part></score-partwise>", "1 1 2 2"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := EndingItinerary(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := EndingItinerary("<score-partwise><part><measure number=\"1\"><barline><repeat direction=\"forward\"/></barline></measure></part></score-partwise>")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := EndingItinerary(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
