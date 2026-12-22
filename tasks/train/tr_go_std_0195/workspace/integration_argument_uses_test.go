package argumentuses

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestArgumentUsesAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"highest index", "%999$s!", "999:str"}, {"stars first", "%*.*f", "1:int,2:int,3:float"}, {"reordered values", "%3$*1$.*2$f and %1$d", "1:int,2:int,3:float"}, {"escaped", "%% %10.3s", "1:str"}, {"width and precision reuse one positional int", "%2$*1$.*1$f", "1:int,2:float"}, {"implicit width then two string arguments", "%% %*s %s", "1:int,2:str,3:str"}, {"largest width index with a gap", "%7$*999$d", "7:int,999:int"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := ArgumentUses(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := ArgumentUses("%1$s %s")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := ArgumentUses(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
