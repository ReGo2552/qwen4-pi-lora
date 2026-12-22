package holecursor

import (
	"bytes"
	"strings"
	"testing"
)

func TestAdditionalTailPunch(t *testing.T) {
	input := "{\"Size\":8,\"Ops\":[\"W 0 6\",\"P 4 20\",\"D 4\",\"H 3\"]}"
	got, err := HoleCursor(input)
	if err != nil {
		t.Fatalf("tail punch: valid input rejected: %v", err)
	}
	want := "-,4"
	if got != want {
		t.Errorf("tail punch mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalZeroExtent(t *testing.T) {
	input := "{\"Size\":4,\"Ops\":[\"W 0 0\",\"D 0\",\"H 2\"]}"
	got, err := HoleCursor(input)
	if err != nil {
		t.Fatalf("zero extent: valid input rejected: %v", err)
	}
	want := "-,2"
	if got != want {
		t.Errorf("zero extent mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalUnknown(t *testing.T) {
	input := "{\"Size\":5,\"Ops\":[\"S 0\"]}"
	got, err := HoleCursor(input)
	if err == nil {
		t.Fatalf("unknown: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}

func TestMixedSeekDiagnostics(t *testing.T) {
	var buf bytes.Buffer
	rows := []ItemResult{{Report: "-,0,4"}, {Diagnostic: "unreadable"}}
	if e := exportSeekRows(&buf, rows); e != nil {
		t.Fatal(e)
	}
	if got := strings.TrimSpace(buf.String()); got != "[[null,0,4],null]" {
		t.Fatalf("typed positions: %s", got)
	}
}
