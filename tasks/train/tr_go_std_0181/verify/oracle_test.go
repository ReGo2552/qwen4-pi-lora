package liftsweep

import (
	"testing"
)

func TestAdditionalUpperTerminal(t *testing.T) {
	input := "{\"Start\":5,\"Direction\":\"DOWN\",\"Cab\":[],\"Hall\":[[1,1],[9,-1]]}"
	got, err := LiftSweep(input)
	if err != nil {
		t.Fatalf("upper terminal: valid input rejected: %v", err)
	}
	want := "1 9"
	if got != want {
		t.Errorf("upper terminal mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalRepeatOneCab(t *testing.T) {
	input := "{\"Start\":5,\"Direction\":\"UP\",\"Cab\":[5,5],\"Hall\":[[5,-1]]}"
	got, err := LiftSweep(input)
	if err != nil {
		t.Fatalf("repeat one cab: valid input rejected: %v", err)
	}
	want := "5"
	if got != want {
		t.Errorf("repeat one cab mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalDirection(t *testing.T) {
	input := "{\"Start\":0,\"Direction\":\"north\",\"Cab\":[],\"Hall\":[]}"
	got, err := LiftSweep(input)
	if err == nil {
		t.Fatalf("direction: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
