package facetsections

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestFacetSectionsAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"triangle crossing", "{\"Level\":0,\"Triangles\":[[[0,0,-1],[4,0,1],[0,4,1]]]}", "0,2:2,0"}, {"lexical trap", "{\"Level\":0,\"Triangles\":[[[2,0,-1],[2,4,1],[18,0,1]]]}", "2,2:10,0"}, {"touching point", "{\"Level\":0,\"Triangles\":[[[0,0,0],[4,0,1],[0,4,1]]]}", ""}, {"lower limit", "{\"Level\":-10000,\"Triangles\":[]}", ""}, {"proper fraction", "{\"Level\":0,\"Triangles\":[[[0,0,-1],[1,0,2],[0,1,2]]]}", "0,1/3:1/3,0"}, {"two facets preserve mesh order", "{\"Level\":0,\"Triangles\":[[[0,0,-1],[4,0,1],[0,4,1]],[[2,1,-1],[6,1,1],[2,7,1]]]}", "0,2:2,0\n2,4:4,1"}, {"entire face on horizontal plane ignored", "{\"Level\":0,\"Triangles\":[[[0,0,0],[1,0,0],[0,1,0]]]}", ""}, {"between negative endpoints", "{\"Level\":-2,\"Triangles\":[[[0,0,-3],[-3,0,0],[0,-3,0]]]}", "-1,0:0,-1"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := FacetSections(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := FacetSections("{\"Level\":0,\"Triangles\":[[[1,2,3]]]}")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := FacetSections(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
