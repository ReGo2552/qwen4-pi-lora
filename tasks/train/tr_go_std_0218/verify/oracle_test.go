package literalmimepart

import (
	"testing"
)

func TestAdditionalNoDecoding(t *testing.T) {
	input := "a\n--a\r\nContent-ID: <document>\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n=3D=0A\r\n--a--"
	got, err := LiteralMimePart(input)
	if err != nil {
		t.Fatalf("no decoding: valid input rejected: %v", err)
	}
	want := "quoted-printable|3d33443d3041"
	if got != want {
		t.Errorf("no decoding mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalOtherFirst(t *testing.T) {
	input := "z\n--z\r\nX-Note: left\r\n\r\nx\r\n--z\r\nContent-ID: <document>\r\n\r\nZ\r\n--z--"
	got, err := LiteralMimePart(input)
	if err != nil {
		t.Fatalf("other first: valid input rejected: %v", err)
	}
	want := "|5a"
	if got != want {
		t.Errorf("other first mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalShort(t *testing.T) {
	input := "q"
	got, err := LiteralMimePart(input)
	if err == nil {
		t.Fatalf("short: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
