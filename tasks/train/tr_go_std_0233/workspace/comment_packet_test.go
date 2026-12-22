package commentpacket

import (
	"testing"
)

func TestSpecCaseAndDuplicates(t *testing.T) {
	input := "artist\n03000000656e6303000000080000004152544953543d6107000000616c62756d3d780a0000004172746973743d623d63"
	got, err := CommentPacket(input)
	if err != nil {
		t.Fatalf("case and duplicates: valid input rejected: %v", err)
	}
	want := "a\nb=c"
	if got != want {
		t.Errorf("case and duplicates mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecAbsent(t *testing.T) {
	input := "x\n0000000000000000"
	got, err := CommentPacket(input)
	if err != nil {
		t.Fatalf("absent: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("absent mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecTruncated(t *testing.T) {
	input := "a\n00000000"
	got, err := CommentPacket(input)
	if err == nil {
		t.Fatalf("truncated: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
