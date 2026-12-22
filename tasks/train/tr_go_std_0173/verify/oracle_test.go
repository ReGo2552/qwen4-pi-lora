package framedisposal

import (
	"testing"
)

func TestAdditionalOverKeepsHole(t *testing.T) {
	input := "{\"Width\":3,\"Frames\":[{\"X\":0,\"Pixels\":\"ABC\",\"Blend\":\"\",\"Dispose\":\"\"},{\"X\":0,\"Pixels\":\".X.\",\"Blend\":\"over\",\"Dispose\":\"previous\"},{\"X\":1,\"Pixels\":\".\",\"Blend\":\"\",\"Dispose\":\"\"}]}"
	got, err := FrameDisposal(input)
	if err != nil {
		t.Fatalf("over keeps hole: valid input rejected: %v", err)
	}
	want := "ABC/AXC/A.C"
	if got != want {
		t.Errorf("over keeps hole mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalInvalidDispose(t *testing.T) {
	input := "{\"Width\":2,\"Frames\":[{\"X\":0,\"Pixels\":\"A\",\"Blend\":\"\",\"Dispose\":\"copy\"}]}"
	got, err := FrameDisposal(input)
	if err == nil {
		t.Fatalf("invalid dispose: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalFullErase(t *testing.T) {
	input := "{\"Width\":2,\"Frames\":[{\"X\":0,\"Pixels\":\"AB\",\"Blend\":\"\",\"Dispose\":\"\"},{\"X\":0,\"Pixels\":\"..\",\"Blend\":\"\",\"Dispose\":\"\"}]}"
	got, err := FrameDisposal(input)
	if err != nil {
		t.Fatalf("full erase: valid input rejected: %v", err)
	}
	want := "AB/.."
	if got != want {
		t.Errorf("full erase mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
