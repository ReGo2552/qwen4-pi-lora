package xmllanguagestack

import (
	"strings"
	"testing"
	"testing/iotest"
)

func XmlLanguageStack(raw string) (string, error) {

	out, err := ItemLanguages(iotest.OneByteReader(strings.NewReader(raw)))
	if err != nil {
		return "", err
	}
	return strings.Join(out, " "), nil

}
func TestRegularResetAndRestore(t *testing.T) {
	input := "<d xml:lang=\"fr\"><item id=\"a\" xml:lang=\"\"/><item id=\"b\"/></d>"
	got, err := XmlLanguageStack(input)
	if err != nil {
		t.Fatalf("reset and restore: %v", err)
	}
	const expected = "a:- b:fr"
	if got != expected {
		t.Errorf("reset and restore: got %q; want %q", got, expected)
	}
}

func TestRegularWrongNamespace(t *testing.T) {
	input := "<item id=\"a\" lang=\"en\"/>"
	got, err := XmlLanguageStack(input)
	if err != nil {
		t.Fatalf("wrong namespace: %v", err)
	}
	const expected = "a:-"
	if got != expected {
		t.Errorf("wrong namespace: got %q; want %q", got, expected)
	}
}

func TestRegularBrokenTree(t *testing.T) {
	input := "<d><item id=\"x\"></d>"
	got, err := XmlLanguageStack(input)
	if err == nil {
		t.Fatalf("invalid broken tree: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
