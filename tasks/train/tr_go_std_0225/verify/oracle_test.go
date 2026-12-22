package mailoffsetkind

import (
	"testing"
)

func TestAdditionalQuarterHour(t *testing.T) {
	input := "02 Jan 2006 00:01:00 +0545"
	got, err := MailOffsetKind(input)
	if err != nil {
		t.Fatalf("quarter hour: valid input rejected: %v", err)
	}
	want := "2006-01-01T18:16:00Z 345"
	if got != want {
		t.Errorf("quarter hour mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalBadMinutes(t *testing.T) {
	input := "01 Mar 2020 10:00:00 +0060"
	got, err := MailOffsetKind(input)
	if err == nil {
		t.Fatalf("bad minutes: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalEmpty(t *testing.T) {
	input := "\n"
	got, err := MailOffsetKind(input)
	if err != nil {
		t.Fatalf("empty: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("empty mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
