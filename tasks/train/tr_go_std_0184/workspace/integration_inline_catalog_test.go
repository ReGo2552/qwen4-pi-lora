package inlinecatalog

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestInlineCatalogAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"blank", "<xliff><trans-unit id=\"u\"><source>old</source><target/></trans-unit></xliff>", "u="}, {"absent", "<xliff><trans-unit id=\"u\"><source>keep &amp; go</source></trans-unit></xliff>", "u=keep & go"}, {"reordered", "<xliff><trans-unit id=\"u\"><source><ph id=\"A\"/> + <ph id=\"B\"/></source><target><ph id=\"B\"/> et <ph id=\"A\"/></target></trans-unit></xliff>", "u={B} et {A}"}, {"two words", "<xliff><trans-unit id=\"u\"><source>A B</source><target>B A</target></trans-unit></xliff>", "u=B A"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := InlineCatalog(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := InlineCatalog("<xliff><trans-unit id=\"u\"><source><ph id=\"a\"/><ph id=\"a\"/></source><target><ph id=\"a\"/></target></trans-unit></xliff>")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := InlineCatalog(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
