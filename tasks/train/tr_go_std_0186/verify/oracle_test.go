package ninjaedges

import (
	"testing"
)

func TestAdditionalDuplicateWithinGroup(t *testing.T) {
	input := "build a: r | q q || q c"
	got, err := NinjaEdges(input)
	if err != nil {
		t.Fatalf("duplicate within group: valid input rejected: %v", err)
	}
	want := "normal=;implicit=q;order=c"
	if got != want {
		t.Errorf("duplicate within group mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalNextToken(t *testing.T) {
	input := "build a: r aa $\n   bb"
	got, err := NinjaEdges(input)
	if err != nil {
		t.Fatalf("next token: valid input rejected: %v", err)
	}
	want := "normal=aa,bb;implicit=;order="
	if got != want {
		t.Errorf("next token mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalDangling(t *testing.T) {
	input := "build a: cc a$"
	got, err := NinjaEdges(input)
	if err == nil {
		t.Fatalf("dangling: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
