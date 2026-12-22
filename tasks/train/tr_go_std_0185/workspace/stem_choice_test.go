package stemchoice

import (
	"testing"
)

func TestSpecBasenameRule(t *testing.T) {
	input := "{\"Target\":\"obj/foo.o\",\"Rules\":[{\"Pattern\":\"%.o\",\"Prereqs\":[\"%.c\",\"config.h\"]}]}"
	got, err := StemChoice(input)
	if err != nil {
		t.Fatalf("basename rule: valid input rejected: %v", err)
	}
	want := "obj/foo.c config.h"
	if got != want {
		t.Errorf("basename rule mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecFirstTied(t *testing.T) {
	input := "{\"Target\":\"a.o\",\"Rules\":[{\"Pattern\":\"%.o\",\"Prereqs\":[\"a\"]},{\"Pattern\":\"%.o\",\"Prereqs\":[\"b\"]}]}"
	got, err := StemChoice(input)
	if err != nil {
		t.Fatalf("first tied: valid input rejected: %v", err)
	}
	want := "a"
	if got != want {
		t.Errorf("first tied mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecShortStem(t *testing.T) {
	input := "{\"Target\":\"src/x.gen.o\",\"Rules\":[{\"Pattern\":\"%.o\",\"Prereqs\":[\"plain\"]},{\"Pattern\":\"%.gen.o\",\"Prereqs\":[\"%.src\"]}]}"
	got, err := StemChoice(input)
	if err != nil {
		t.Fatalf("short stem: valid input rejected: %v", err)
	}
	want := "src/x.src"
	if got != want {
		t.Errorf("short stem mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSlashRule(t *testing.T) {
	input := "{\"Target\":\"src/z.o\",\"Rules\":[{\"Pattern\":\"src/%.o\",\"Prereqs\":[\"gen/%.c\"]}]}"
	got, err := StemChoice(input)
	if err != nil {
		t.Fatalf("slash rule: valid input rejected: %v", err)
	}
	want := "gen/z.c"
	if got != want {
		t.Errorf("slash rule mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecEmptyStem(t *testing.T) {
	input := "{\"Target\":\".o\",\"Rules\":[{\"Pattern\":\"%.o\",\"Prereqs\":[\"x\"]}]}"
	got, err := StemChoice(input)
	if err == nil {
		t.Fatalf("empty stem: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecExtraWildcard(t *testing.T) {
	input := "{\"Target\":\"x\",\"Rules\":[{\"Pattern\":\"%%\",\"Prereqs\":[\"x\"]}]}"
	got, err := StemChoice(input)
	if err == nil {
		t.Fatalf("extra wildcard: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecGlobalFallbackVersusSlashSpecificTarget(t *testing.T) {
	input := "{\"Target\":\"pkg/a.o\",\"Rules\":[{\"Pattern\":\"%.o\",\"Prereqs\":[\"%.c\"]},{\"Pattern\":\"pkg/%.o\",\"Prereqs\":[\"other/%.c\"]}]}"
	got, err := StemChoice(input)
	if err != nil {
		t.Fatalf("global fallback versus slash-specific target: valid input rejected: %v", err)
	}
	want := "pkg/a.c"
	if got != want {
		t.Errorf("global fallback versus slash-specific target mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSuffixMustMatchEntireBasename(t *testing.T) {
	input := "{\"Target\":\"src/a.o.bak\",\"Rules\":[{\"Pattern\":\"%.o\",\"Prereqs\":[\"%.c\"]},{\"Pattern\":\"%.bak\",\"Prereqs\":[\"%\"]}]}"
	got, err := StemChoice(input)
	if err != nil {
		t.Fatalf("suffix must match entire basename: valid input rejected: %v", err)
	}
	want := "src/a.o"
	if got != want {
		t.Errorf("suffix must match entire basename mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
