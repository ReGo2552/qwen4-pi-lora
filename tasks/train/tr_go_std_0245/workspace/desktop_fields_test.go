package desktopfields

import (
	"testing"
)

func TestSpecSpacedNames(t *testing.T) {
	input := "{\"Args\":[\"show\",\"%F\"],\"Files\":[\"one two\",\"z\"]}"
	got, err := DesktopFields(input)
	if err != nil {
		t.Fatalf("spaced names: valid input rejected: %v", err)
	}
	want := "[\"show\",\"one two\",\"z\"]"
	if got != want {
		t.Errorf("spaced names mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecIconAndTitle(t *testing.T) {
	input := "{\"Args\":[\"%i\",\"app=%c\",\"%%\"],\"Icon\":\"red\",\"Name\":\"Paper Box\"}"
	got, err := DesktopFields(input)
	if err != nil {
		t.Fatalf("icon and title: valid input rejected: %v", err)
	}
	want := "[\"--icon\",\"red\",\"app=Paper Box\",\"%\"]"
	if got != want {
		t.Errorf("icon and title mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecEmbeddedFiles(t *testing.T) {
	input := "{\"Args\":[\"list=%F\"]}"
	got, err := DesktopFields(input)
	if err == nil {
		t.Fatalf("embedded files: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecNoFile(t *testing.T) {
	input := "{\"Args\":[\"%f\",\"x\"]}"
	got, err := DesktopFields(input)
	if err != nil {
		t.Fatalf("no file: valid input rejected: %v", err)
	}
	want := "[\"x\"]"
	if got != want {
		t.Errorf("no file mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
