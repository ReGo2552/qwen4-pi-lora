package ninjaedges

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestNinjaEdgesAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"joined word", "build a: cp fol$\n  der/x", "normal=folder/x;implicit=;order="}, {"stronger role", "build a: cc z a | z x || x y", "normal=z,a;implicit=x;order=y"}, {"escapes", "build out$:n: cp a$ b $$tmp foo$:x", "normal=a b,$tmp,foo:x;implicit=;order="}, {"order only", "build out: stamp || dir", "normal=;implicit=;order=dir"}, {"escaped colon followed by order-only dependency", "build object$:new: compile source$:v | manifest || cache$ dir", "normal=source:v;implicit=manifest;order=cache dir"}, {"merged spelling is deduplicated", "build p: cp ab$\n    c | abc || stage", "normal=abc;implicit=;order=stage"}, {"phony rule with no actual inputs", "build placeholder: phony", "normal=;implicit=;order="}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := NinjaEdges(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := NinjaEdges("build out: cc || x | y")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := NinjaEdges(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
