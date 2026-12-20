package objtextureseams

import (
	"testing"
)

func TestExtraEmptyObj(t *testing.T) {
	input := "# draft"
	got, err := ObjTextureSeams(input)
	if err != nil {
		t.Fatalf("empty OBJ: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("empty OBJ: got %q; want %q", got, expected)
	}
}

func TestExtraForwardVertex(t *testing.T) {
	input := "vt 1 1\nf 1/1 1/1 1/1\nv 1 1 1"
	got, err := ObjTextureSeams(input)
	if err == nil {
		t.Fatalf("invalid forward vertex: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraNegativeVertex(t *testing.T) {
	input := "v 1 1 1\nvt 0 0\nvt 1 0\nf -1/2 -1/1 -1/1"
	got, err := ObjTextureSeams(input)
	if err != nil {
		t.Fatalf("negative vertex: %v", err)
	}
	const expected = "1:1,2"
	if got != expected {
		t.Errorf("negative vertex: got %q; want %q", got, expected)
	}
}

func TestExtraWrongArity(t *testing.T) {
	input := "v 0 1"
	got, err := ObjTextureSeams(input)
	if err == nil {
		t.Fatalf("invalid wrong arity: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
