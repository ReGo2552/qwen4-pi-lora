package examplemanifest

import (
	"testing"
)

func TestAdditionalRootExample(t *testing.T) {
	input := "package p_test\nfunc Example(){\n// Output:\n}"
	got, err := ExampleManifest(input)
	if err != nil {
		t.Fatalf("root example: valid input rejected: %v", err)
	}
	want := "Example:ordered"
	if got != want {
		t.Errorf("root example mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalMissingOutput(t *testing.T) {
	input := "package p_test\nfunc ExampleFoo(){}"
	got, err := ExampleManifest(input)
	if err != nil {
		t.Fatalf("missing output: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("missing output mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalSkipParameters(t *testing.T) {
	input := "package p_test\nfunc ExampleFoo(v int){\n// Output: x\n}"
	got, err := ExampleManifest(input)
	if err != nil {
		t.Fatalf("skip parameters: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("skip parameters mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
