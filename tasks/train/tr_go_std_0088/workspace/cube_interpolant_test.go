package cubeinterpolant

import (
	"testing"
)

func TestRegularInteriorInterpolation(t *testing.T) {
	input := "SAMPLE 0.25 0.50 0.75\nDOMAIN_MIN 0 0 0\nDOMAIN_MAX 1 1 1\nLUT_3D_SIZE 2\n0 0 0\n1 0 0\n0 1 0\n1 1 0\n0 0 1\n1 0 1\n0 1 1\n1 1 1"
	got, err := CubeInterpolant(input)
	if err != nil {
		t.Fatalf("interior interpolation: %v", err)
	}
	const expected = "0.250 0.500 0.750"
	if got != expected {
		t.Errorf("interior interpolation: got %q; want %q", got, expected)
	}
}

func TestRegularAxisDomains(t *testing.T) {
	input := "SAMPLE 3 1 -3\nDOMAIN_MIN 1 -1 -4\nDOMAIN_MAX 5 3 0\nLUT_3D_SIZE 2\n0 0 0\n1 0 0\n0 1 0\n1 1 0\n0 0 1\n1 0 1\n0 1 1\n1 1 1"
	got, err := CubeInterpolant(input)
	if err != nil {
		t.Fatalf("axis domains: %v", err)
	}
	const expected = "0.500 0.500 0.250"
	if got != expected {
		t.Errorf("axis domains: got %q; want %q", got, expected)
	}
}

func TestRegularClipping(t *testing.T) {
	input := "SAMPLE 12 -1 0.8\nDOMAIN_MIN 0 0 0\nDOMAIN_MAX 1 1 1\nLUT_3D_SIZE 2\n0 0 0\n1 0 0\n0 1 0\n1 1 0\n0 0 1\n1 0 1\n0 1 1\n1 1 1"
	got, err := CubeInterpolant(input)
	if err != nil {
		t.Fatalf("clipping: %v", err)
	}
	const expected = "1.000 0.000 0.800"
	if got != expected {
		t.Errorf("clipping: got %q; want %q", got, expected)
	}
}

func TestRegularFlatDomain(t *testing.T) {
	input := "SAMPLE 0.25 0.50 0.75\nDOMAIN_MIN 0 1 0\nDOMAIN_MAX 1 1 1\nLUT_3D_SIZE 2\n0 0 0\n1 0 0\n0 1 0\n1 1 0\n0 0 1\n1 0 1\n0 1 1\n1 1 1"
	got, err := CubeInterpolant(input)
	if err == nil {
		t.Fatalf("invalid flat domain: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
