package propstatquilt

import (
	"testing"
)

func TestSpecSameLocal(t *testing.T) {
	input := "<r><propstat><status>HTTP/1.1 200 OK</status><prop><a xmlns=\"u\">x</a><a xmlns=\"v\">y</a></prop></propstat></r>"
	got, err := PropstatQuilt(input)
	if err != nil {
		t.Fatalf("same local: valid input rejected: %v", err)
	}
	want := "{u}a=x\n{v}a=y"
	if got != want {
		t.Errorf("same local mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecDenied(t *testing.T) {
	input := "<r><propstat><status>HTTP/1.1 404</status><prop><a>z</a></prop></propstat></r>"
	got, err := PropstatQuilt(input)
	if err != nil {
		t.Fatalf("denied: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("denied mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBadStatus(t *testing.T) {
	input := "<r><propstat><status>unknown</status></propstat></r>"
	got, err := PropstatQuilt(input)
	if err == nil {
		t.Fatalf("bad status: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
