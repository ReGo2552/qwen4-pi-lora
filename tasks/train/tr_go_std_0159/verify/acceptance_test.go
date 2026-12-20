package parallellsystem

import (
	"testing"
)

func TestExtraUnicode(t *testing.T) {
	input := "2\nж\nж=жё\nё=!"
	got, err := ParallelLsystem(input)
	if err != nil {
		t.Fatalf("unicode: %v", err)
	}
	const expected = "жё!"
	if got != expected {
		t.Errorf("unicode: got %q; want %q", got, expected)
	}
}

func TestExtraIdentity(t *testing.T) {
	input := "0\nA\nA="
	got, err := ParallelLsystem(input)
	if err != nil {
		t.Fatalf("identity: %v", err)
	}
	const expected = "A"
	if got != expected {
		t.Errorf("identity: got %q; want %q", got, expected)
	}
}

func TestExtraUnmapped(t *testing.T) {
	input := "3\n.\nX=."
	got, err := ParallelLsystem(input)
	if err != nil {
		t.Fatalf("unmapped: %v", err)
	}
	const expected = "."
	if got != expected {
		t.Errorf("unmapped: got %q; want %q", got, expected)
	}
}

func TestExtraEmptyAxiom(t *testing.T) {
	input := "0\n"
	got, err := ParallelLsystem(input)
	if err != nil {
		t.Fatalf("empty axiom: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("empty axiom: got %q; want %q", got, expected)
	}
}
