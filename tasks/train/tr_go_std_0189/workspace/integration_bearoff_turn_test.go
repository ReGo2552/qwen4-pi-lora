package bearoffturn

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestBearoffTurnAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"four doubles", "{\"Points\":[4,0,0,0,0,0],\"Dice\":[1,1]}", "4:4"}, {"one die highest", "{\"Points\":[1,0,0,0,0,0],\"Dice\":[2,5]}", "1:5"}, {"move then off", "{\"Points\":[0,0,0,1,0,0],\"Dice\":[2,2]}", "2:4"}, {"no pieces", "{\"Points\":[0,0,0,0,0,0],\"Dice\":[2,6]}", "0:0"}, {"middle pair can play both as movement", "{\"Points\":[0,0,0,0,0,1],\"Dice\":[2,3]}", "2:5"}, {"oversized die can remove highest of several", "{\"Points\":[1,0,0,1,0,0],\"Dice\":[6,4]}", "2:10"}, {"four moves on long point", "{\"Points\":[0,0,0,0,1,0],\"Dice\":[1,1]}", "4:4"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := BearoffTurn(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := BearoffTurn("{\"Points\":[1,1,1,1,1,1],\"Dice\":[0,3]}")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := BearoffTurn(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
