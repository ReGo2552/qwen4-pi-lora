package ninjaedges

import (
	"testing"
)

func TestSpecJoinedWord(t *testing.T) {
	input := "build a: cp fol$\n  der/x"
	got, err := NinjaEdges(input)
	if err != nil {
		t.Fatalf("joined word: valid input rejected: %v", err)
	}
	want := "normal=folder/x;implicit=;order="
	if got != want {
		t.Errorf("joined word mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecStrongerRole(t *testing.T) {
	input := "build a: cc z a | z x || x y"
	got, err := NinjaEdges(input)
	if err != nil {
		t.Fatalf("stronger role: valid input rejected: %v", err)
	}
	want := "normal=z,a;implicit=x;order=y"
	if got != want {
		t.Errorf("stronger role mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecEscapes(t *testing.T) {
	input := "build out$:n: cp a$ b $$tmp foo$:x"
	got, err := NinjaEdges(input)
	if err != nil {
		t.Fatalf("escapes: valid input rejected: %v", err)
	}
	want := "normal=a b,$tmp,foo:x;implicit=;order="
	if got != want {
		t.Errorf("escapes mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOrderOnly(t *testing.T) {
	input := "build out: stamp || dir"
	got, err := NinjaEdges(input)
	if err != nil {
		t.Fatalf("order only: valid input rejected: %v", err)
	}
	want := "normal=;implicit=;order=dir"
	if got != want {
		t.Errorf("order only mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBadOrder(t *testing.T) {
	input := "build out: cc || x | y"
	got, err := NinjaEdges(input)
	if err == nil {
		t.Fatalf("bad order: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecNoRule(t *testing.T) {
	input := "build out: "
	got, err := NinjaEdges(input)
	if err == nil {
		t.Fatalf("no rule: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecEscapedColonFollowedByOrderOnlyDependency(t *testing.T) {
	input := "build object$:new: compile source$:v | manifest || cache$ dir"
	got, err := NinjaEdges(input)
	if err != nil {
		t.Fatalf("escaped colon followed by order-only dependency: valid input rejected: %v", err)
	}
	want := "normal=source:v;implicit=manifest;order=cache dir"
	if got != want {
		t.Errorf("escaped colon followed by order-only dependency mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMergedSpellingIsDeduplicated(t *testing.T) {
	input := "build p: cp ab$\n    c | abc || stage"
	got, err := NinjaEdges(input)
	if err != nil {
		t.Fatalf("merged spelling is deduplicated: valid input rejected: %v", err)
	}
	want := "normal=abc;implicit=;order=stage"
	if got != want {
		t.Errorf("merged spelling is deduplicated mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecPhonyRuleWithNoActualInputs(t *testing.T) {
	input := "build placeholder: phony"
	got, err := NinjaEdges(input)
	if err != nil {
		t.Fatalf("phony rule with no actual inputs: valid input rejected: %v", err)
	}
	want := "normal=;implicit=;order="
	if got != want {
		t.Errorf("phony rule with no actual inputs mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecRepeatedHardBoundary(t *testing.T) {
	input := "build out: r || aa || zz"
	got, err := NinjaEdges(input)
	if err == nil {
		t.Fatalf("repeated hard boundary: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
