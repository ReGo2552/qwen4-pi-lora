package qrclanguagelookup

import (
	"testing"
)

func TestExtraBadDuplicate(t *testing.T) {
	input := "|:/a\n<RCC><qresource><file>a</file><file>a</file></qresource></RCC>"
	got, err := QrcLanguageLookup(input)
	if err == nil {
		t.Fatalf("invalid bad duplicate: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraOtherLangOnly(t *testing.T) {
	input := "en|:/a\n<RCC><qresource lang=\"de\"><file>a</file></qresource></RCC>"
	got, err := QrcLanguageLookup(input)
	if err == nil {
		t.Fatalf("invalid other lang only: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraAliasWithSubdir(t *testing.T) {
	input := "|:/ui/icons/a\n<RCC><qresource prefix=\"ui\"><file alias=\"icons/a\">red.png</file></qresource></RCC>"
	got, err := QrcLanguageLookup(input)
	if err != nil {
		t.Fatalf("alias with subdir: %v", err)
	}
	const expected = "red.png"
	if got != expected {
		t.Errorf("alias with subdir: got %q; want %q", got, expected)
	}
}
