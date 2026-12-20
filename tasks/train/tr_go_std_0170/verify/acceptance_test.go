package embeddedcolumnlist

import (
	"testing"
)

func TestExtraSuppression(t *testing.T) {
	input := "simple"
	got, err := EmbeddedColumnList(input)
	if err != nil {
		t.Fatalf("suppression: %v", err)
	}
	const expected = "A"
	if got != expected {
		t.Errorf("suppression: got %q; want %q", got, expected)
	}
}

func TestExtraNilInterface(t *testing.T) {
	input := "nil"
	got, err := EmbeddedColumnList(input)
	if err == nil {
		t.Fatalf("invalid nil interface: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraExplicitEmptyTag(t *testing.T) {
	input := "all"
	got, err := EmbeddedColumnList(input)
	if err != nil {
		t.Fatalf("explicit empty tag: %v", err)
	}
	const expected = "Name,Code,tail"
	if got != expected {
		t.Errorf("explicit empty tag: got %q; want %q", got, expected)
	}
}
