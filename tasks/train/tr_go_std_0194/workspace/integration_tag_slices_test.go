package tagslices

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestTagSlicesAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"negative only", "!internal\nx\n// tag::internal[]\nhide\n// end::internal[]\ny", "x\ny"}, {"same tag twice", "a\n// tag::a[]\n1\n// tag::a[]\n2\n// end::a[]\n3\n// end::a[]", "1\n2\n3"}, {"crossing", "a,b\n// tag::a[]\nx\n// tag::b[]\ny\n// end::a[]\nz\n// end::b[]", "x\ny\nz"}, {"whitespace kept", "\n x  ", " x  "}, {"same-name nested exclusion", "!skip\nkeep\n// tag::skip[]\n// tag::skip[]\nx\n// end::skip[]\ny\n// end::skip[]\nend", "keep\nend"}, {"closing a positive does not remove negative", "r,!x\n// tag::r[]\na\n// tag::x[]\nb\n// end::r[]\nc\n// end::x[]", "a"}, {"different tags with same prefix", "foo\n// tag::foobar[]\nlong\n// end::foobar[]\n// tag::foo[]\nshort\n// end::foo[]", "short"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := TagSlices(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := TagSlices("a\n// tag::a[]\nx")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := TagSlices(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
