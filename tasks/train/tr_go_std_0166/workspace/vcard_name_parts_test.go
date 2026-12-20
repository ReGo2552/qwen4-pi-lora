package vcardnameparts

import (
	"testing"
)

func TestRegularEscapedSeparator(t *testing.T) {
	input := "Doe\\, Jr.;Al;B,C;;"
	got, err := VcardNameParts(input)
	if err != nil {
		t.Fatalf("escaped separator: %v", err)
	}
	const expected = "[[\"Doe, Jr.\"],[\"Al\"],[\"B\",\"C\"],[\"\"],[\"\"]]"
	if got != expected {
		t.Errorf("escaped separator: got %q; want %q", got, expected)
	}
}

func TestRegularEmptyComponents(t *testing.T) {
	input := ";;;;"
	got, err := VcardNameParts(input)
	if err != nil {
		t.Fatalf("empty components: %v", err)
	}
	const expected = "[[\"\"],[\"\"],[\"\"],[\"\"],[\"\"]]"
	if got != expected {
		t.Errorf("empty components: got %q; want %q", got, expected)
	}
}

func TestRegularBadCount(t *testing.T) {
	input := "x;y"
	got, err := VcardNameParts(input)
	if err == nil {
		t.Fatalf("invalid bad count: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
