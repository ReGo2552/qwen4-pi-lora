package liftsweep

import (
	"testing"
)

func TestSpecDefaultSweep(t *testing.T) {
	input := "{\"Start\":5,\"Direction\":\"\",\"Cab\":[3,7],\"Hall\":[]}"
	got, err := LiftSweep(input)
	if err != nil {
		t.Fatalf("default sweep: valid input rejected: %v", err)
	}
	want := "7 3"
	if got != want {
		t.Errorf("default sweep mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOppositeAhead(t *testing.T) {
	input := "{\"Start\":3,\"Direction\":\"UP\",\"Cab\":[1],\"Hall\":[[7,-1]]}"
	got, err := LiftSweep(input)
	if err != nil {
		t.Fatalf("opposite ahead: valid input rejected: %v", err)
	}
	want := "7 1"
	if got != want {
		t.Errorf("opposite ahead mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSameFloorTwoDirections(t *testing.T) {
	input := "{\"Start\":2,\"Direction\":\"UP\",\"Cab\":[4],\"Hall\":[[2,-1],[2,1]]}"
	got, err := LiftSweep(input)
	if err != nil {
		t.Fatalf("same floor two directions: valid input rejected: %v", err)
	}
	want := "2 4 2"
	if got != want {
		t.Errorf("same floor two directions mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecIdle(t *testing.T) {
	input := "{\"Start\":0,\"Direction\":\"DOWN\",\"Cab\":[],\"Hall\":[]}"
	got, err := LiftSweep(input)
	if err != nil {
		t.Fatalf("idle: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("idle mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBadButton(t *testing.T) {
	input := "{\"Start\":2,\"Direction\":\"UP\",\"Cab\":[],\"Hall\":[[4,0]]}"
	got, err := LiftSweep(input)
	if err == nil {
		t.Fatalf("bad button: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecBadFloor(t *testing.T) {
	input := "{\"Start\":8,\"Direction\":\"DOWN\",\"Cab\":[52],\"Hall\":[]}"
	got, err := LiftSweep(input)
	if err == nil {
		t.Fatalf("bad floor: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
