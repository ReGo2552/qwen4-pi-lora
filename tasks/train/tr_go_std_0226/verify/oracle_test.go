package zoneboundend

import (
	"testing"
)

func TestAdditionalExactTransitionStartsNewInterval(t *testing.T) {
	input := "America/New_York|2024-03-10T07:00:00Z"
	got, err := ZoneBoundEnd(input)
	if err != nil {
		t.Fatalf("exact transition starts new interval: valid input rejected: %v", err)
	}
	want := "-14400|2024-11-03T06:00:00Z|-18000"
	if got != want {
		t.Errorf("exact transition starts new interval mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalBeforeEuropeanTransition(t *testing.T) {
	input := "Europe/Berlin|2024-03-31T00:59:59Z"
	got, err := ZoneBoundEnd(input)
	if err != nil {
		t.Fatalf("before European transition: valid input rejected: %v", err)
	}
	want := "3600|2024-03-31T01:00:00Z|7200"
	if got != want {
		t.Errorf("before European transition mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalBadStamp(t *testing.T) {
	input := "UTC|tomorrow"
	got, err := ZoneBoundEnd(input)
	if err == nil {
		t.Fatalf("bad stamp: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
