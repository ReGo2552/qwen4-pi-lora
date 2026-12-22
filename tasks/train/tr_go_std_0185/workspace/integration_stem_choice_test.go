package stemchoice

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestStemChoiceAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"basename rule", "{\"Target\":\"obj/foo.o\",\"Rules\":[{\"Pattern\":\"%.o\",\"Prereqs\":[\"%.c\",\"config.h\"]}]}", "obj/foo.c config.h"}, {"first tied", "{\"Target\":\"a.o\",\"Rules\":[{\"Pattern\":\"%.o\",\"Prereqs\":[\"a\"]},{\"Pattern\":\"%.o\",\"Prereqs\":[\"b\"]}]}", "a"}, {"short stem", "{\"Target\":\"src/x.gen.o\",\"Rules\":[{\"Pattern\":\"%.o\",\"Prereqs\":[\"plain\"]},{\"Pattern\":\"%.gen.o\",\"Prereqs\":[\"%.src\"]}]}", "src/x.src"}, {"slash rule", "{\"Target\":\"src/z.o\",\"Rules\":[{\"Pattern\":\"src/%.o\",\"Prereqs\":[\"gen/%.c\"]}]}", "gen/z.c"}, {"global fallback versus slash-specific target", "{\"Target\":\"pkg/a.o\",\"Rules\":[{\"Pattern\":\"%.o\",\"Prereqs\":[\"%.c\"]},{\"Pattern\":\"pkg/%.o\",\"Prereqs\":[\"other/%.c\"]}]}", "pkg/a.c"}, {"suffix must match entire basename", "{\"Target\":\"src/a.o.bak\",\"Rules\":[{\"Pattern\":\"%.o\",\"Prereqs\":[\"%.c\"]},{\"Pattern\":\"%.bak\",\"Prereqs\":[\"%\"]}]}", "src/a.o"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := StemChoice(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := StemChoice("{\"Target\":\".o\",\"Rules\":[{\"Pattern\":\"%.o\",\"Prereqs\":[\"x\"]}]}")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := StemChoice(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
