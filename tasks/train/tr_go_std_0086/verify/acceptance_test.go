package dxfwirewalk

import (
	"testing"
)

func TestExtraDanglingX(t *testing.T) {
	input := "0\nSECTION\n2\nENTITIES\n0\nLWPOLYLINE\n8\n0\n90\n2\n70\n0\n10\n1\n20\n2\n10\n4\n20\n6\n10\n9\n0\nENDSEC\n0\nEOF"
	got, err := DxfWireWalk(input)
	if err == nil {
		t.Fatalf("invalid dangling x: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraNegativeCoordinates(t *testing.T) {
	input := "0\nSECTION\n2\nENTITIES\n0\nLWPOLYLINE\n8\nTrace\n90\n2\n70\n1\n10\n-1\n20\n-1\n10\n2\n20\n3\n0\nENDSEC\n0\nEOF"
	got, err := DxfWireWalk(input)
	if err != nil {
		t.Fatalf("negative coordinates: %v", err)
	}
	const expected = "Trace 10.00"
	if got != expected {
		t.Errorf("negative coordinates: got %q; want %q", got, expected)
	}
}

func TestExtraNoEof(t *testing.T) {
	input := "0\nSECTION\n2\nENTITIES\n0\nLWPOLYLINE\n8\n0\n90\n2\n70\n0\n10\n0\n20\n0\n10\n1\n20\n1"
	got, err := DxfWireWalk(input)
	if err == nil {
		t.Fatalf("invalid no eof: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraEmptySection(t *testing.T) {
	input := "0\nSECTION\n2\nENTITIES\n0\nENDSEC\n0\nEOF"
	got, err := DxfWireWalk(input)
	if err != nil {
		t.Fatalf("empty section: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("empty section: got %q; want %q", got, expected)
	}
}
