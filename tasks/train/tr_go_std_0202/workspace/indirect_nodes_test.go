package indirectnodes

import (
	"testing"
)

func TestSpecExactPartStart(t *testing.T) {
	input := "{\"Parts\":[{\"Name\":\"a\",\"Base\":7,\"Preamble\":\"é\",\"Body\":\"\\u001f\\nHello\\n\"}],\"Tags\":[7]}"
	got, err := IndirectNodes(input)
	if err != nil {
		t.Fatalf("exact part start: valid input rejected: %v", err)
	}
	want := "a@2=Hello"
	if got != want {
		t.Errorf("exact part start mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOverlappingMultibyte(t *testing.T) {
	input := "{\"Parts\":[{\"Name\":\"a\",\"Base\":0,\"Preamble\":\"\",\"Body\":\"ééé\"},{\"Name\":\"b\",\"Base\":4,\"Preamble\":\"\",\"Body\":\"xyz\"}],\"Tags\":[]}"
	got, err := IndirectNodes(input)
	if err == nil {
		t.Fatalf("overlapping multibyte: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecLaterNode(t *testing.T) {
	input := "{\"Parts\":[{\"Name\":\"one\",\"Base\":0,\"Preamble\":\"\",\"Body\":\"\\u001f\\nA\\nxx\\u001f\\nB\\n\"}],\"Tags\":[6]}"
	got, err := IndirectNodes(input)
	if err != nil {
		t.Fatalf("later node: valid input rejected: %v", err)
	}
	want := "one@6=B"
	if got != want {
		t.Errorf("later node mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNewPart(t *testing.T) {
	input := "{\"Parts\":[{\"Name\":\"a\",\"Base\":0,\"Preamble\":\"\",\"Body\":\"\\u001f\\nA\\n\"},{\"Name\":\"b\",\"Base\":4,\"Preamble\":\"π\",\"Body\":\"\\u001f\\nB\\n\"}],\"Tags\":[0,4]}"
	got, err := IndirectNodes(input)
	if err != nil {
		t.Fatalf("new part: valid input rejected: %v", err)
	}
	want := "a@0=A\nb@2=B"
	if got != want {
		t.Errorf("new part mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecGap(t *testing.T) {
	input := "{\"Parts\":[{\"Name\":\"a\",\"Base\":1,\"Preamble\":\"\",\"Body\":\"abc\"},{\"Name\":\"b\",\"Base\":10,\"Preamble\":\"\",\"Body\":\"abc\"}],\"Tags\":[8]}"
	got, err := IndirectNodes(input)
	if err == nil {
		t.Fatalf("gap: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecMiddle(t *testing.T) {
	input := "{\"Parts\":[{\"Name\":\"a\",\"Base\":0,\"Preamble\":\"\",\"Body\":\"\\u001f\\nA\\n\"}],\"Tags\":[2]}"
	got, err := IndirectNodes(input)
	if err == nil {
		t.Fatalf("middle: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
