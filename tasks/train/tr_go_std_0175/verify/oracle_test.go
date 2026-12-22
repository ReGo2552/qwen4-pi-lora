package recordoverlays

import (
	"testing"
)

func TestAdditionalChain(t *testing.T) {
	input := "{\"Fields\":[{\"Name\":\"P\",\"Bytes\":1,\"Occurs\":0,\"Redefines\":\"\"},{\"Name\":\"A\",\"Bytes\":6,\"Occurs\":1,\"Redefines\":\"\"},{\"Name\":\"B\",\"Bytes\":1,\"Occurs\":1,\"Redefines\":\"A\"},{\"Name\":\"C\",\"Bytes\":2,\"Occurs\":1,\"Redefines\":\"B\"}]}"
	got, err := RecordOverlays(input)
	if err != nil {
		t.Fatalf("chain: valid input rejected: %v", err)
	}
	want := "P@0:1,A@1:6,B@1:1,C@1:2;size=7"
	if got != want {
		t.Errorf("chain mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalNegativeOccurs(t *testing.T) {
	input := "{\"Fields\":[{\"Name\":\"Q\",\"Bytes\":1,\"Occurs\":-2,\"Redefines\":\"\"}]}"
	got, err := RecordOverlays(input)
	if err == nil {
		t.Fatalf("negative occurs: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalManyCopies(t *testing.T) {
	input := "{\"Fields\":[{\"Name\":\"Q\",\"Bytes\":9,\"Occurs\":3,\"Redefines\":\"\"}]}"
	got, err := RecordOverlays(input)
	if err != nil {
		t.Fatalf("many copies: valid input rejected: %v", err)
	}
	want := "Q@0:27;size=27"
	if got != want {
		t.Errorf("many copies mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
