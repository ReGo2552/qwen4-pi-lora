package commentpacket

import (
	"testing"
)

func TestAdditionalUnicodeVendor(t *testing.T) {
	input := "TITLE\n0c000000d181d182d183d0b4d0b8d18f010000000e0000007469746c653dd0bdd0bed187d18c"
	got, err := CommentPacket(input)
	if err != nil {
		t.Fatalf("unicode vendor: valid input rejected: %v", err)
	}
	want := "ночь"
	if got != want {
		t.Errorf("unicode vendor mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalUnkeyed(t *testing.T) {
	input := "K\n01000000780100000003000000626164"
	got, err := CommentPacket(input)
	if err == nil {
		t.Fatalf("unkeyed: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalTrailing(t *testing.T) {
	input := "X\n000000000000000000"
	got, err := CommentPacket(input)
	if err == nil {
		t.Fatalf("trailing: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
