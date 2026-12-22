package zoneboundend

import (
	"testing"
)

func TestSpecSpringGap(t *testing.T) {
	input := "America/New_York|2024-03-10T06:59:59Z"
	got, err := ZoneBoundEnd(input)
	if err != nil {
		t.Fatalf("spring gap: valid input rejected: %v", err)
	}
	want := "-18000|2024-03-10T07:00:00Z|-14400"
	if got != want {
		t.Errorf("spring gap mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecAutumnFold(t *testing.T) {
	input := "Europe/Berlin|2024-10-27T00:55:00Z"
	got, err := ZoneBoundEnd(input)
	if err != nil {
		t.Fatalf("autumn fold: valid input rejected: %v", err)
	}
	want := "7200|2024-10-27T01:00:00Z|3600"
	if got != want {
		t.Errorf("autumn fold mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecUtc(t *testing.T) {
	input := "UTC|2024-02-29T11:00:00Z"
	got, err := ZoneBoundEnd(input)
	if err != nil {
		t.Fatalf("utc: valid input rejected: %v", err)
	}
	want := "0|open"
	if got != want {
		t.Errorf("utc mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecInvalidInput(t *testing.T) {
	input := "Local|2024-02-01T11:00:00Z"
	got, err := ZoneBoundEnd(input)
	if err == nil {
		t.Fatalf("invalid input: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
