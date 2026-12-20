package toolargannotations

import (
	"testing"
)

func TestRegularIndentedExample(t *testing.T) {
	input := "package demo\n //go:generate echo not\n//go:generate echo yes"
	got, err := ToolArgAnnotations(input)
	if err != nil {
		t.Fatalf("indented example: %v", err)
	}
	const expected = "3:echo yes"
	if got != expected {
		t.Errorf("indented example: got %q; want %q", got, expected)
	}
}

func TestRegularLiteral(t *testing.T) {
	input := "package p\nconst X=\"//go:generate test\""
	got, err := ToolArgAnnotations(input)
	if err != nil {
		t.Fatalf("literal: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("literal: got %q; want %q", got, expected)
	}
}

func TestRegularMalformedGoSource(t *testing.T) {
	input := "package !"
	got, err := ToolArgAnnotations(input)
	if err == nil {
		t.Fatalf("invalid malformed Go source: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
