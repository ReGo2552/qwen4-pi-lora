package main

import (
	"testing"
)

func TestPublishedLoopMillis(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "R0lGODlhAgABAIEAAAAFtAAAAAAAAAAAACH/C05FVFNDQVBFMi4wAwECAAAh+QQAAgAAACwAAAAAAgABAAAIBQABAAgIACH5BAEEAAEALAAAAAACAAEAgRkGswAAAAAAAAAAAAgFAAEACAgAIfkEAQcAAQAsAAAAAAIAAQCBMgeyAAAAAAAAAAAACAUAAQAICAA7", want: "130", bad: false},
		{input: "R0lGODlhAgABAIEAAAAFtAAAAAAAAAAAACH/C05FVFNDQVBFMi4wAwECAAAsAAAAAAIAAQAACAUAAQAICAA7", want: "0", bad: false},
		{input: "bm8gZ2lm", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := LoopMillis(c.input)
			if c.bad {
				if err == nil {
					t.Fatalf("input %q: expected error, got %q", c.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("input %q: %v", c.input, err)
			}
			if got != c.want {
				t.Errorf("input %q: got %q, want %q", c.input, got, c.want)
			}
		})
	}
}
