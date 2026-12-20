package varyaxisunion

import (
	"net/http"
	"strings"
	"testing"
)

func VaryAxisUnion(raw string) (string, error) {

	lines := strings.Split(raw, "\n")
	h := http.Header{"X-Keep": []string{"yes"}}
	for _, line := range lines[:len(lines)-1] {
		h.Add("Vary", line)
	}
	RegisterAxis(h, lines[len(lines)-1])
	return strings.Join(h.Values("Vary"), "|") + "/" + h.Get("X-Keep"), nil

}
func TestRegularFoldedDuplicate(t *testing.T) {
	input := "Accept, Foo\naccept\nBar"
	got, err := VaryAxisUnion(input)
	if err != nil {
		t.Fatalf("folded duplicate: %v", err)
	}
	const expected = "Accept, Foo, Bar/yes"
	if got != expected {
		t.Errorf("folded duplicate: got %q; want %q", got, expected)
	}
}

func TestRegularStar(t *testing.T) {
	input := "Origin\n*, X\nX"
	got, err := VaryAxisUnion(input)
	if err != nil {
		t.Fatalf("star: %v", err)
	}
	const expected = "*/yes"
	if got != expected {
		t.Errorf("star: got %q; want %q", got, expected)
	}
}

func TestRegularEmpty(t *testing.T) {
	input := ""
	got, err := VaryAxisUnion(input)
	if err != nil {
		t.Fatalf("empty: %v", err)
	}
	const expected = "/yes"
	if got != expected {
		t.Errorf("empty: got %q; want %q", got, expected)
	}
}
