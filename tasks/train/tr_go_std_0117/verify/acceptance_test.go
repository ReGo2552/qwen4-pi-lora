package ldrawhierarchy

import (
	"testing"
)

func TestExtraUndefined(t *testing.T) {
	input := "MODEL s\nUSE absent 1 0 2\nEND\nSHOW s"
	got, err := LdrawHierarchy(input)
	if err == nil {
		t.Fatalf("invalid undefined: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraCycleTwo(t *testing.T) {
	input := "MODEL x\nUSE y 0 0 1\nEND\nMODEL y\nUSE x 0 1 3\nEND\nSHOW x"
	got, err := LdrawHierarchy(input)
	if err == nil {
		t.Fatalf("invalid cycle two: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraQuarterTurnTranslated(t *testing.T) {
	input := "MODEL j\nDOT k 1 -2\nEND\nMODEL r\nUSE j 3 4 1\nEND\nSHOW r"
	got, err := LdrawHierarchy(input)
	if err != nil {
		t.Fatalf("quarter turn translated: %v", err)
	}
	const expected = "k@5,5"
	if got != expected {
		t.Errorf("quarter turn translated: got %q; want %q", got, expected)
	}
}

func TestExtraMissingClose(t *testing.T) {
	input := "MODEL x\nSHOW x"
	got, err := LdrawHierarchy(input)
	if err == nil {
		t.Fatalf("invalid missing close: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
