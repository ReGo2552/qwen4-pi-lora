package xmllanguagestack

import (
	"testing"
)

func TestExtraShadowed(t *testing.T) {
	input := "<a xml:lang=\"de\"><b xml:lang=\"it\"><item id=\"i\"/></b><item id=\"j\"/></a>"
	got, err := XmlLanguageStack(input)
	if err != nil {
		t.Fatalf("shadowed: %v", err)
	}
	const expected = "i:it j:de"
	if got != expected {
		t.Errorf("shadowed: got %q; want %q", got, expected)
	}
}

func TestExtraSingleItem(t *testing.T) {
	input := "<item id=\"2\" xml:lang=\"ru\"/>"
	got, err := XmlLanguageStack(input)
	if err != nil {
		t.Fatalf("single item: %v", err)
	}
	const expected = "2:ru"
	if got != expected {
		t.Errorf("single item: got %q; want %q", got, expected)
	}
}

func TestExtraWithoutItems(t *testing.T) {
	input := "<doc/>"
	got, err := XmlLanguageStack(input)
	if err != nil {
		t.Fatalf("without items: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("without items: got %q; want %q", got, expected)
	}
}
