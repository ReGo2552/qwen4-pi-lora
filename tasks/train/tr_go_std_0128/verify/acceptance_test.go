package multipartrootpart

import (
	"testing"
)

func TestExtraAbsent(t *testing.T) {
	input := "z|x=text"
	got, err := MultipartRootPart(input)
	if err == nil {
		t.Fatalf("invalid absent: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraEmptyRootBody(t *testing.T) {
	input := "a|<a>="
	got, err := MultipartRootPart(input)
	if err != nil {
		t.Fatalf("empty root body: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("empty root body: got %q; want %q", got, expected)
	}
}

func TestExtraNoParts(t *testing.T) {
	input := ""
	got, err := MultipartRootPart(input)
	if err == nil {
		t.Fatalf("invalid no parts: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
