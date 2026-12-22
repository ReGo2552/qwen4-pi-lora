package dscpageindex

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestDscPageIndexAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"deferred", "%%Pages: (atend)\n%%Page: (Title page) 1\n%%Trailer\n%%Pages: 1", "Title page"}, {"included document", "%%Pages: 1\n%%BeginDocument: a\n%%BeginDocument: b\n%%EndDocument\n%%Page: hidden 2\n%%EndDocument\n%%Page: book 1", "book"}, {"empty", "%%Pages: 0", ""}, {"two labels", "%%Pages: 2\n%%Page: i 1\n%%Page: (ii v) 2", "i|ii v"}, {"nested trailer cannot end outer page declarations", "%%Pages: 2\n%%Page: front 1\n%%BeginDocument: inner\n%%Trailer\n%%Pages: 17\n%%EndDocument\n%%Page: (fold out) 2", "front|fold out"}, {"commented out keyword is not a page", "%%Pages: 1\n% %%Page: no 1\n%%Page: (Page 1) 1", "Page 1"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := DscPageIndex(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := DscPageIndex("%%Pages: 1\n%%Page: A 2")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := DscPageIndex(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
