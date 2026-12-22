package latesttable

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestLatestTableAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"qualified spacing", "[[fruit]]\n[[fruit . rate]]\nx = \"a\"", "fruit[0].rate[0].x=a"}, {"local numbering", "[[p]]\n[[p.k]]\na=\"1\"\n[[p]]\n[[p.k]]\na=\"2\"", "p[0].k[0].a=1\np[1].k[0].a=2"}, {"new siblings", "[[p]]\n[[p.k]]\n[[p.k]]\nx=\"a=b\"", "p[0].k[1].x=a=b"}, {"empty file", "# no values", ""}, {"strings containing separators and escaped quotes", "[[p]]\nx = \"a=\\\"b\\\"\"", "p[0].x=a=\"b\""}, {"same field name on successive child instances", "[[m]]\n[[m.x]]\na=\"c\"\n[[m.x]]\na=\"d\"", "m[0].x[0].a=c\nm[0].x[1].a=d"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := LatestTable(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := LatestTable("[[p]]\nx=\"A\"\nx=\"B\"")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := LatestTable(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
