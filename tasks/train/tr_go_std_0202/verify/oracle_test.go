package indirectnodes

import (
	"testing"
)

func TestAdditionalByteOffsetAfterUnicode(t *testing.T) {
	input := "{\"Parts\":[{\"Name\":\"one\",\"Base\":2,\"Preamble\":\"head\",\"Body\":\"π\\u001f\\nKey\\n\"}],\"Tags\":[4]}"
	got, err := IndirectNodes(input)
	if err != nil {
		t.Fatalf("byte offset after unicode: valid input rejected: %v", err)
	}
	want := "one@6=Key"
	if got != want {
		t.Errorf("byte offset after unicode mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalRepeatedTag(t *testing.T) {
	input := "{\"Parts\":[{\"Name\":\"x\",\"Base\":1,\"Preamble\":\"\",\"Body\":\"\\u001f\\nT\\n\"}],\"Tags\":[1,1]}"
	got, err := IndirectNodes(input)
	if err != nil {
		t.Fatalf("repeated tag: valid input rejected: %v", err)
	}
	want := "x@0=T\nx@0=T"
	if got != want {
		t.Errorf("repeated tag mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalInvalidStart(t *testing.T) {
	input := "{\"Parts\":[{\"Name\":\"q\",\"Base\":2,\"Preamble\":\"\",\"Body\":\"abc\"}],\"Tags\":[0]}"
	got, err := IndirectNodes(input)
	if err == nil {
		t.Fatalf("invalid start: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
