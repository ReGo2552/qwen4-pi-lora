package mailoffsetkind

import (
	"testing"
)

func TestSpecUnknownAndKnown(t *testing.T) {
	input := "02 Jan 2006 15:04:05 -0000\n02 Jan 2006 15:04:05 +0000"
	got, err := MailOffsetKind(input)
	if err != nil {
		t.Fatalf("unknown and known: valid input rejected: %v", err)
	}
	want := "2006-01-02T15:04:05Z unknown\n2006-01-02T15:04:05Z 0"
	if got != want {
		t.Errorf("unknown and known mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNegativeHalfHour(t *testing.T) {
	input := "03 Feb 2020 10:00:00 -0330"
	got, err := MailOffsetKind(input)
	if err != nil {
		t.Fatalf("negative half hour: valid input rejected: %v", err)
	}
	want := "2020-02-03T13:30:00Z -210"
	if got != want {
		t.Errorf("negative half hour mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNamedZone(t *testing.T) {
	input := "02 Jan 2006 15:04:05 GMT"
	got, err := MailOffsetKind(input)
	if err == nil {
		t.Fatalf("named zone: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
