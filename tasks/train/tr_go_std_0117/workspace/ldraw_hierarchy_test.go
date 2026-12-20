package ldrawhierarchy

import (
	"testing"
)

func TestRegularNestedTransforms(t *testing.T) {
	input := "MODEL main\nUSE a 2 3 1\nEND\nMODEL a\nUSE b 1 0 3\nEND\nMODEL b\nDOT red 2 1\nEND\nSHOW main"
	got, err := LdrawHierarchy(input)
	if err != nil {
		t.Fatalf("nested transforms: %v", err)
	}
	const expected = "red@4,5"
	if got != expected {
		t.Errorf("nested transforms: got %q; want %q", got, expected)
	}
}

func TestRegularReuse(t *testing.T) {
	input := "MODEL a\nDOT b 1 0\nEND\nMODEL m\nUSE a 0 0 1\nUSE a 0 0 3\nEND\nSHOW m"
	got, err := LdrawHierarchy(input)
	if err != nil {
		t.Fatalf("reuse: %v", err)
	}
	const expected = "b@0,1 b@0,-1"
	if got != expected {
		t.Errorf("reuse: got %q; want %q", got, expected)
	}
}

func TestRegularEmpty(t *testing.T) {
	input := "MODEL a\nEND\nSHOW a"
	got, err := LdrawHierarchy(input)
	if err != nil {
		t.Fatalf("empty: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("empty: got %q; want %q", got, expected)
	}
}

func TestRegularSelfReference(t *testing.T) {
	input := "MODEL a\nUSE a 0 0 0\nEND\nSHOW a"
	got, err := LdrawHierarchy(input)
	if err == nil {
		t.Fatalf("invalid self reference: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
