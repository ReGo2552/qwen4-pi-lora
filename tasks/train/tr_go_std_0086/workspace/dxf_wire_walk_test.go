package dxfwirewalk

import (
	"testing"
)

func TestRegularInclined(t *testing.T) {
	input := "0\nSECTION\n2\nENTITIES\n0\nLWPOLYLINE\n8\n0\n90\n2\n70\n0\n10\n0\n20\n0\n10\n3\n20\n4\n0\nENDSEC\n0\nEOF"
	got, err := DxfWireWalk(input)
	if err != nil {
		t.Fatalf("inclined: %v", err)
	}
	const expected = "0 5.00"
	if got != expected {
		t.Errorf("inclined: got %q; want %q", got, expected)
	}
}

func TestRegularClosedFlagBits(t *testing.T) {
	input := "0\nSECTION\n2\nENTITIES\n0\nLWPOLYLINE\n8\nA\n90\n3\n70\n129\n10\n0\n20\n0\n10\n3\n20\n0\n10\n3\n20\n4\n0\nENDSEC\n0\nEOF"
	got, err := DxfWireWalk(input)
	if err != nil {
		t.Fatalf("closed flag bits: %v", err)
	}
	const expected = "A 12.00"
	if got != expected {
		t.Errorf("closed flag bits: got %q; want %q", got, expected)
	}
}

func TestRegularCountMismatch(t *testing.T) {
	input := "0\nSECTION\n2\nENTITIES\n0\nLWPOLYLINE\n8\n0\n90\n3\n70\n0\n10\n0\n20\n0\n10\n4\n20\n5\n0\nENDSEC\n0\nEOF"
	got, err := DxfWireWalk(input)
	if err == nil {
		t.Fatalf("invalid count mismatch: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestRegularOpenTriangle(t *testing.T) {
	input := "0\nSECTION\n2\nENTITIES\n0\nLWPOLYLINE\n8\n0\n90\n3\n70\n0\n10\n0\n20\n0\n10\n3\n20\n0\n10\n3\n20\n4\n0\nENDSEC\n0\nEOF"
	got, err := DxfWireWalk(input)
	if err != nil {
		t.Fatalf("open triangle: %v", err)
	}
	const expected = "0 7.00"
	if got != expected {
		t.Errorf("open triangle: got %q; want %q", got, expected)
	}
}

func TestRegularStraightOnly(t *testing.T) {
	input := "0\nSECTION\n2\nENTITIES\n0\nLWPOLYLINE\n8\n0\n90\n2\n70\n0\n10\n0\n20\n0\n10\n1\n20\n0\n42\n1\n0\nENDSEC\n0\nEOF"
	got, err := DxfWireWalk(input)
	if err == nil {
		t.Fatalf("invalid straight only: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
