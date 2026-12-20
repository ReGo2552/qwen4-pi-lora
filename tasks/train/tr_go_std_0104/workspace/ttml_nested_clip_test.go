package ttmlnestedclip

import (
	"testing"
)

func TestRegularParentAndEndOrigins(t *testing.T) {
	input := "<tt tickRate=\"10\"><div begin=\"1s\" end=\"4s\"><p id=\"a\" begin=\"3t\" end=\"8t\"/></div></tt>"
	got, err := TtmlNestedClip(input)
	if err != nil {
		t.Fatalf("parent and end origins: %v", err)
	}
	const expected = "a@13:18"
	if got != expected {
		t.Errorf("parent and end origins: got %q; want %q", got, expected)
	}
}

func TestRegularClipByParent(t *testing.T) {
	input := "<tt><body dur=\"8t\"><p id=\"x\" begin=\"6t\" dur=\"9t\"/><p id=\"y\" begin=\"8t\"/></body></tt>"
	got, err := TtmlNestedClip(input)
	if err != nil {
		t.Fatalf("clip by parent: %v", err)
	}
	const expected = "x@6:8"
	if got != expected {
		t.Errorf("clip by parent: got %q; want %q", got, expected)
	}
}

func TestRegularNoDuration(t *testing.T) {
	input := "<tt><p id=\"no\"/></tt>"
	got, err := TtmlNestedClip(input)
	if err == nil {
		t.Fatalf("invalid no duration: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestRegularMixedNesting(t *testing.T) {
	input := "<tt><div></tt>"
	got, err := TtmlNestedClip(input)
	if err == nil {
		t.Fatalf("invalid mixed nesting: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
