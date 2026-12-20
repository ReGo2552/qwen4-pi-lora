package toolargannotations

import (
	"testing"
)

func TestExtraTabAndPrefix(t *testing.T) {
	input := "package k\n//go:generates x\n//go:generate\techo ok"
	got, err := ToolArgAnnotations(input)
	if err != nil {
		t.Fatalf("tab and prefix: %v", err)
	}
	const expected = "3:echo ok"
	if got != expected {
		t.Errorf("tab and prefix: got %q; want %q", got, expected)
	}
}

func TestExtraCommentBlock(t *testing.T) {
	input := "package b\n/*\n//go:generate no\n*/"
	got, err := ToolArgAnnotations(input)
	if err != nil {
		t.Fatalf("comment block: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("comment block: got %q; want %q", got, expected)
	}
}

func TestExtraTwo(t *testing.T) {
	input := "package x\n//go:generate a\n//go:generate b"
	got, err := ToolArgAnnotations(input)
	if err != nil {
		t.Fatalf("two: %v", err)
	}
	const expected = "2:a\n3:b"
	if got != expected {
		t.Errorf("two: got %q; want %q", got, expected)
	}
}
