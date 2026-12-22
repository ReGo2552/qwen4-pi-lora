package framedisposal

import (
	"testing"
)

func TestSpecImplicitSource(t *testing.T) {
	input := "{\"Width\":2,\"Frames\":[{\"X\":0,\"Pixels\":\"AB\",\"Blend\":\"source\",\"Dispose\":\"none\"},{\"X\":0,\"Pixels\":\".C\",\"Blend\":\"\",\"Dispose\":\"none\"}]}"
	got, err := FrameDisposal(input)
	if err != nil {
		t.Fatalf("implicit source: valid input rejected: %v", err)
	}
	want := "AB/.C"
	if got != want {
		t.Errorf("implicit source mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecRestorePrior(t *testing.T) {
	input := "{\"Width\":3,\"Frames\":[{\"X\":0,\"Pixels\":\"ABC\",\"Blend\":\"source\",\"Dispose\":\"none\"},{\"X\":1,\"Pixels\":\"X\",\"Blend\":\"over\",\"Dispose\":\"previous\"},{\"X\":0,\"Pixels\":\"Z\",\"Blend\":\"over\",\"Dispose\":\"none\"}]}"
	got, err := FrameDisposal(input)
	if err != nil {
		t.Fatalf("restore prior: valid input rejected: %v", err)
	}
	want := "ABC/AXC/ZBC"
	if got != want {
		t.Errorf("restore prior mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecClearRectangle(t *testing.T) {
	input := "{\"Width\":3,\"Frames\":[{\"X\":0,\"Pixels\":\"ABC\",\"Blend\":\"\",\"Dispose\":\"\"},{\"X\":0,\"Pixels\":\".Y\",\"Blend\":\"over\",\"Dispose\":\"background\"},{\"X\":2,\"Pixels\":\"Z\",\"Blend\":\"\",\"Dispose\":\"\"}]}"
	got, err := FrameDisposal(input)
	if err != nil {
		t.Fatalf("clear rectangle: valid input rejected: %v", err)
	}
	want := "ABC/AYC/..Z"
	if got != want {
		t.Errorf("clear rectangle mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecTransparentFirst(t *testing.T) {
	input := "{\"Width\":1,\"Frames\":[{\"X\":0,\"Pixels\":\".\",\"Blend\":\"over\",\"Dispose\":\"previous\"}]}"
	got, err := FrameDisposal(input)
	if err != nil {
		t.Fatalf("transparent first: valid input rejected: %v", err)
	}
	want := "."
	if got != want {
		t.Errorf("transparent first mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecClipForbidden(t *testing.T) {
	input := "{\"Width\":1,\"Frames\":[{\"X\":1,\"Pixels\":\"A\",\"Blend\":\"\",\"Dispose\":\"\"}]}"
	got, err := FrameDisposal(input)
	if err == nil {
		t.Fatalf("clip forbidden: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecBadPixel(t *testing.T) {
	input := "{\"Width\":2,\"Frames\":[{\"X\":0,\"Pixels\":\"ab\",\"Blend\":\"\",\"Dispose\":\"\"}]}"
	got, err := FrameDisposal(input)
	if err == nil {
		t.Fatalf("bad pixel: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
