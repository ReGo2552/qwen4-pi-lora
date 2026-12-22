package facetsections

import (
	"testing"
)

func TestAdditionalEdgeLiesOnPlane(t *testing.T) {
	input := "{\"Level\":0,\"Triangles\":[[[5,2,0],[-1,4,0],[0,0,4]]]}"
	got, err := FacetSections(input)
	if err != nil {
		t.Fatalf("edge lies on plane: valid input rejected: %v", err)
	}
	want := "-1,4:5,2"
	if got != want {
		t.Errorf("edge lies on plane mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalUpperEndpointExcludes(t *testing.T) {
	input := "{\"Level\":1,\"Triangles\":[[[0,0,-1],[4,0,1],[0,4,1]]]}"
	got, err := FacetSections(input)
	if err != nil {
		t.Fatalf("upper endpoint excludes: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("upper endpoint excludes mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalBadNumber(t *testing.T) {
	input := "{\"Level\":20000,\"Triangles\":[]}"
	got, err := FacetSections(input)
	if err == nil {
		t.Fatalf("bad number: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
