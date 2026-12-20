package httplocationreference

import (
	"testing"
)

func TestExtraOnlyQuery(t *testing.T) {
	input := "307|?k=2"
	got, err := HttpLocationReference(input)
	if err != nil {
		t.Fatalf("only query: %v", err)
	}
	const expected = "https://example.test/a/page?k=2"
	if got != expected {
		t.Errorf("only query: got %q; want %q", got, expected)
	}
}

func TestExtraEmptyDestination(t *testing.T) {
	input := "308|"
	got, err := HttpLocationReference(input)
	if err == nil {
		t.Fatalf("invalid empty destination: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraBadSyntax(t *testing.T) {
	input := "301|%zz"
	got, err := HttpLocationReference(input)
	if err == nil {
		t.Fatalf("invalid bad syntax: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
