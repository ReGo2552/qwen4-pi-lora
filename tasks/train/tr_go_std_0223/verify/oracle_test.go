package launchersplit

import (
	"testing"
)

func TestAdditionalSingleQuoteBackslash(t *testing.T) {
	input := "#!/usr/bin/env -S tool 'a\\b' \"\""
	got, err := LauncherSplit(input)
	if err != nil {
		t.Fatalf("single quote backslash: valid input rejected: %v", err)
	}
	want := "[\"tool\",\"a\\\\b\",\"\"]"
	if got != want {
		t.Errorf("single quote backslash mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalRelative(t *testing.T) {
	input := "#!python"
	got, err := LauncherSplit(input)
	if err == nil {
		t.Fatalf("relative: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalNoExpansion(t *testing.T) {
	input := "#!/usr/bin/env -S tool $HOME"
	got, err := LauncherSplit(input)
	if err != nil {
		t.Fatalf("no expansion: valid input rejected: %v", err)
	}
	want := "[\"tool\",\"$HOME\"]"
	if got != want {
		t.Errorf("no expansion mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
