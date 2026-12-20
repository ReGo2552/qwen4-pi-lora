package cubeinterpolant

import (
	"testing"
)

func TestExtraOutputNotClipped(t *testing.T) {
	input := "SAMPLE 0.25 0.50 0.75\nDOMAIN_MIN 0 0 0\nDOMAIN_MAX 1 1 1\nLUT_3D_SIZE 2\n0 0 0\n2 0 0\n0 -1 0\n2 -1 0\n0 0 3\n2 0 3\n0 -1 3\n2 -1 3"
	got, err := CubeInterpolant(input)
	if err != nil {
		t.Fatalf("output not clipped: %v", err)
	}
	const expected = "0.500 -0.500 2.250"
	if got != expected {
		t.Errorf("output not clipped: got %q; want %q", got, expected)
	}
}

func TestExtraIncompleteTable(t *testing.T) {
	input := "SAMPLE 0.25 0.50 0.75\nDOMAIN_MIN 0 0 0\nDOMAIN_MAX 1 1 1\nLUT_3D_SIZE 2\n0 0 0\n1 0 0\n0 1 0\n1 1 0\n0 0 1\n1 0 1\n0 1 1"
	got, err := CubeInterpolant(input)
	if err == nil {
		t.Fatalf("invalid incomplete table: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraBlueCorner(t *testing.T) {
	input := "SAMPLE 0 0 1\nDOMAIN_MIN 0 0 0\nDOMAIN_MAX 1 1 1\nLUT_3D_SIZE 2\n0 0 0\n1 0 0\n0 1 0\n1 1 0\n0 0 1\n1 0 1\n0 1 1\n1 1 1"
	got, err := CubeInterpolant(input)
	if err != nil {
		t.Fatalf("blue corner: %v", err)
	}
	const expected = "0.000 0.000 1.000"
	if got != expected {
		t.Errorf("blue corner: got %q; want %q", got, expected)
	}
}

func TestExtraZeroDomain(t *testing.T) {
	input := "SAMPLE 0.25 0.50 0.75\nDOMAIN_MIN 0 0 0\nDOMAIN_MAX 0 1 1\nLUT_3D_SIZE 2\n0 0 0\n1 0 0\n0 1 0\n1 1 0\n0 0 1\n1 0 1\n0 1 1\n1 1 1"
	got, err := CubeInterpolant(input)
	if err == nil {
		t.Fatalf("invalid zero domain: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
