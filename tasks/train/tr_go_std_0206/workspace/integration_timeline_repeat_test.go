package timelinerepeat

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestTimelineRepeatAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"default sequence number", "{\"End\":4,\"StartNumber\":0,\"Timeline\":[{\"D\":2,\"R\":1}]}", "1@0+2,2@2+2"}, {"repeat boundary", "{\"End\":10,\"StartNumber\":4,\"Timeline\":[{\"T\":0,\"D\":2,\"R\":-1},{\"T\":6,\"D\":4,\"R\":0}]}", "4@0+2,5@2+2,6@4+2,7@6+4"}, {"explicit gap", "{\"End\":8,\"StartNumber\":3,\"Timeline\":[{\"T\":2,\"D\":2,\"R\":0},{\"T\":6,\"D\":1,\"R\":1}]}", "3@2+2,4@6+1,5@7+1"}, {"period tail", "{\"End\":6,\"StartNumber\":1,\"Timeline\":[{\"D\":3,\"R\":-1}]}", "1@0+3,2@3+3"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := TimelineRepeat(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := TimelineRepeat("{\"End\":4,\"StartNumber\":1,\"Timeline\":[{\"T\":1,\"D\":2,\"R\":-1}]}")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := TimelineRepeat(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
