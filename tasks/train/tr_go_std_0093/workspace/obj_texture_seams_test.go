package objtextureseams

import (
	"testing"
)

func TestRegularNegativeUv(t *testing.T) {
	input := "v 1 1 1\nv 2 2 2\nvt 0 0\nvt 0 0\nvt 1 1\nf 1/-1 2/1 1/2"
	got, err := ObjTextureSeams(input)
	if err != nil {
		t.Fatalf("negative UV: %v", err)
	}
	const expected = "1:2,3"
	if got != expected {
		t.Errorf("negative UV: got %q; want %q", got, expected)
	}
}

func TestRegularSeamFree(t *testing.T) {
	input := "v 1 1 1\nv 2 2 2\nvt 0 0\nvt 0 0\nvt 1 1\nf 1/2 2/1 1/2"
	got, err := ObjTextureSeams(input)
	if err != nil {
		t.Fatalf("seam free: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("seam free: got %q; want %q", got, expected)
	}
}

func TestRegularOutOfRange(t *testing.T) {
	input := "v 1 1 1\nv 2 2 2\nvt 0 0\nvt 0 0\nvt 1 1\nf 1/4 1/1 2/1"
	got, err := ObjTextureSeams(input)
	if err == nil {
		t.Fatalf("invalid out of range: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestRegularSameCoordinateDifferentIds(t *testing.T) {
	input := "v 1 1 1\nv 2 2 2\nvt 0 0\nvt 0 0\nvt 1 1\nf 2/1 2/2 1/2"
	got, err := ObjTextureSeams(input)
	if err != nil {
		t.Fatalf("same coordinate different ids: %v", err)
	}
	const expected = "2:1,2"
	if got != expected {
		t.Errorf("same coordinate different ids: got %q; want %q", got, expected)
	}
}
