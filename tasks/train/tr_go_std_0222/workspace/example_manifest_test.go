package examplemanifest

import (
	"testing"
)

func TestSpecEmptyDirective(t *testing.T) {
	input := "package p_test\nfunc ExampleZero(){\n// Output:\n}\nfunc ExampleMiss(){}"
	got, err := ExampleManifest(input)
	if err != nil {
		t.Fatalf("empty directive: valid input rejected: %v", err)
	}
	want := "ExampleZero:ordered"
	if got != want {
		t.Errorf("empty directive mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSourceOrder(t *testing.T) {
	input := "package p_test\nfunc ExampleZ(){\n// Unordered output: z\n}\nfunc ExampleA(){\n// Output: a\n}"
	got, err := ExampleManifest(input)
	if err != nil {
		t.Fatalf("source order: valid input rejected: %v", err)
	}
	want := "ExampleZ:unordered\nExampleA:ordered"
	if got != want {
		t.Errorf("source order mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBadFile(t *testing.T) {
	input := "package x\nfunc Example("
	got, err := ExampleManifest(input)
	if err == nil {
		t.Fatalf("bad file: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
