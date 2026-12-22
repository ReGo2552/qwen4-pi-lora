package literalmimepart

import (
	"testing"
)

func TestSpecQuotedLiteral(t *testing.T) {
	input := "x\n--x\r\nContent-ID: <document>\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n=41\r\n--x--\r\n"
	got, err := LiteralMimePart(input)
	if err != nil {
		t.Fatalf("quoted literal: valid input rejected: %v", err)
	}
	want := "quoted-printable|3d3431"
	if got != want {
		t.Errorf("quoted literal mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecPlain(t *testing.T) {
	input := "q\n--q\r\nContent-ID: <document>\r\n\r\nHello\r\n--q--\r\n"
	got, err := LiteralMimePart(input)
	if err != nil {
		t.Fatalf("plain: valid input rejected: %v", err)
	}
	want := "|48656c6c6f"
	if got != want {
		t.Errorf("plain mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMissing(t *testing.T) {
	input := "x\n--x--\r\n"
	got, err := LiteralMimePart(input)
	if err == nil {
		t.Fatalf("missing: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
