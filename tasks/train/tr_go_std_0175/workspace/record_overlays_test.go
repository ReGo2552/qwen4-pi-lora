package recordoverlays

import (
	"testing"
)

func TestSpecDefaultOccurs(t *testing.T) {
	input := "{\"Fields\":[{\"Name\":\"X\",\"Bytes\":3,\"Occurs\":0,\"Redefines\":\"\"}]}"
	got, err := RecordOverlays(input)
	if err != nil {
		t.Fatalf("default occurs: valid input rejected: %v", err)
	}
	want := "X@0:3;size=3"
	if got != want {
		t.Errorf("default occurs mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecShortOverlay(t *testing.T) {
	input := "{\"Fields\":[{\"Name\":\"A\",\"Bytes\":8,\"Occurs\":1,\"Redefines\":\"\"},{\"Name\":\"B\",\"Bytes\":1,\"Occurs\":2,\"Redefines\":\"A\"},{\"Name\":\"C\",\"Bytes\":1,\"Occurs\":1,\"Redefines\":\"\"}]}"
	got, err := RecordOverlays(input)
	if err != nil {
		t.Fatalf("short overlay: valid input rejected: %v", err)
	}
	want := "A@0:8,B@0:2,C@8:1;size=9"
	if got != want {
		t.Errorf("short overlay mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecWiderView(t *testing.T) {
	input := "{\"Fields\":[{\"Name\":\"X\",\"Bytes\":2,\"Occurs\":2,\"Redefines\":\"\"},{\"Name\":\"Y\",\"Bytes\":7,\"Occurs\":1,\"Redefines\":\"X\"}]}"
	got, err := RecordOverlays(input)
	if err != nil {
		t.Fatalf("wider view: valid input rejected: %v", err)
	}
	want := "X@0:4,Y@0:7;size=7"
	if got != want {
		t.Errorf("wider view mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecReusedName(t *testing.T) {
	input := "{\"Fields\":[{\"Name\":\"Q\",\"Bytes\":2,\"Occurs\":1,\"Redefines\":\"\"},{\"Name\":\"Q\",\"Bytes\":2,\"Occurs\":1,\"Redefines\":\"\"}]}"
	got, err := RecordOverlays(input)
	if err == nil {
		t.Fatalf("reused name: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecFutureTarget(t *testing.T) {
	input := "{\"Fields\":[{\"Name\":\"X\",\"Bytes\":1,\"Occurs\":1,\"Redefines\":\"Y\"}]}"
	got, err := RecordOverlays(input)
	if err == nil {
		t.Fatalf("future target: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecZeroBytes(t *testing.T) {
	input := "{\"Fields\":[{\"Name\":\"P\",\"Bytes\":0,\"Occurs\":1,\"Redefines\":\"\"}]}"
	got, err := RecordOverlays(input)
	if err == nil {
		t.Fatalf("zero bytes: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
