package qrclanguagelookup

import (
	"testing"
)

func TestRegularLocalizedAlias(t *testing.T) {
	input := "de|:/menu/m\n<RCC><qresource prefix=\"/menu\"><file alias=\"m\">main.txt</file></qresource><qresource prefix=\"menu\" lang=\"de\"><file alias=\"m\">de.txt</file></qresource></RCC>"
	got, err := QrcLanguageLookup(input)
	if err != nil {
		t.Fatalf("localized alias: %v", err)
	}
	const expected = "de.txt"
	if got != expected {
		t.Errorf("localized alias: got %q; want %q", got, expected)
	}
}

func TestRegularNeutralFallback(t *testing.T) {
	input := "xx|:/a\n<RCC><qresource><file>a</file></qresource></RCC>"
	got, err := QrcLanguageLookup(input)
	if err != nil {
		t.Fatalf("neutral fallback: %v", err)
	}
	const expected = "a"
	if got != expected {
		t.Errorf("neutral fallback: got %q; want %q", got, expected)
	}
}

func TestRegularNoPath(t *testing.T) {
	input := "en|:/q\n<RCC/>"
	got, err := QrcLanguageLookup(input)
	if err == nil {
		t.Fatalf("invalid no path: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
