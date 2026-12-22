package facetsections

import (
	"testing"
)

func TestSpecTriangleCrossing(t *testing.T) {
	input := "{\"Level\":0,\"Triangles\":[[[0,0,-1],[4,0,1],[0,4,1]]]}"
	got, err := FacetSections(input)
	if err != nil {
		t.Fatalf("triangle crossing: valid input rejected: %v", err)
	}
	want := "0,2:2,0"
	if got != want {
		t.Errorf("triangle crossing mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecLexicalTrap(t *testing.T) {
	input := "{\"Level\":0,\"Triangles\":[[[2,0,-1],[2,4,1],[18,0,1]]]}"
	got, err := FacetSections(input)
	if err != nil {
		t.Fatalf("lexical trap: valid input rejected: %v", err)
	}
	want := "2,2:10,0"
	if got != want {
		t.Errorf("lexical trap mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecTouchingPoint(t *testing.T) {
	input := "{\"Level\":0,\"Triangles\":[[[0,0,0],[4,0,1],[0,4,1]]]}"
	got, err := FacetSections(input)
	if err != nil {
		t.Fatalf("touching point: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("touching point mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecLowerLimit(t *testing.T) {
	input := "{\"Level\":-10000,\"Triangles\":[]}"
	got, err := FacetSections(input)
	if err != nil {
		t.Fatalf("lower limit: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("lower limit mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecProperFraction(t *testing.T) {
	input := "{\"Level\":0,\"Triangles\":[[[0,0,-1],[1,0,2],[0,1,2]]]}"
	got, err := FacetSections(input)
	if err != nil {
		t.Fatalf("proper fraction: valid input rejected: %v", err)
	}
	want := "0,1/3:1/3,0"
	if got != want {
		t.Errorf("proper fraction mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecInvalidFace(t *testing.T) {
	input := "{\"Level\":0,\"Triangles\":[[[1,2,3]]]}"
	got, err := FacetSections(input)
	if err == nil {
		t.Fatalf("invalid face: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecTwoFacetsPreserveMeshOrder(t *testing.T) {
	input := "{\"Level\":0,\"Triangles\":[[[0,0,-1],[4,0,1],[0,4,1]],[[2,1,-1],[6,1,1],[2,7,1]]]}"
	got, err := FacetSections(input)
	if err != nil {
		t.Fatalf("two facets preserve mesh order: valid input rejected: %v", err)
	}
	want := "0,2:2,0\n2,4:4,1"
	if got != want {
		t.Errorf("two facets preserve mesh order mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecEntireFaceOnHorizontalPlaneIgnored(t *testing.T) {
	input := "{\"Level\":0,\"Triangles\":[[[0,0,0],[1,0,0],[0,1,0]]]}"
	got, err := FacetSections(input)
	if err != nil {
		t.Fatalf("entire face on horizontal plane ignored: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("entire face on horizontal plane ignored mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBetweenNegativeEndpoints(t *testing.T) {
	input := "{\"Level\":-2,\"Triangles\":[[[0,0,-3],[-3,0,0],[0,-3,0]]]}"
	got, err := FacetSections(input)
	if err != nil {
		t.Fatalf("between negative endpoints: valid input rejected: %v", err)
	}
	want := "-1,0:0,-1"
	if got != want {
		t.Errorf("between negative endpoints mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
