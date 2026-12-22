package launchersplit

import (
	"testing"
)

func TestSpecQuotedEmpty(t *testing.T) {
	input := "#!/usr/bin/env -S tool \"\" end"
	got, err := LauncherSplit(input)
	if err != nil {
		t.Fatalf("quoted empty: valid input rejected: %v", err)
	}
	want := "[\"tool\",\"\",\"end\"]"
	if got != want {
		t.Errorf("quoted empty mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOneDirectArg(t *testing.T) {
	input := "#!/opt/editor -a wide"
	got, err := LauncherSplit(input)
	if err != nil {
		t.Fatalf("one direct arg: valid input rejected: %v", err)
	}
	want := "[\"/opt/editor\",\"-a wide\"]"
	if got != want {
		t.Errorf("one direct arg mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecEscapedSpace(t *testing.T) {
	input := "#!/usr/bin/env -S run foot\\ note"
	got, err := LauncherSplit(input)
	if err != nil {
		t.Fatalf("escaped space: valid input rejected: %v", err)
	}
	want := "[\"run\",\"foot note\"]"
	if got != want {
		t.Errorf("escaped space mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecUnclosed(t *testing.T) {
	input := "#!/usr/bin/env -S tool \"x"
	got, err := LauncherSplit(input)
	if err == nil {
		t.Fatalf("unclosed: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
