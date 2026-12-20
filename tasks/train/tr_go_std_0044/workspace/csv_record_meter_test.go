package main

import (
	"testing"
)

func TestPublishedRecordOffsets(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "a,b\n\"c\nd\",e\n", want: "4,12", bad: false},
		{input: "x", want: "1", bad: false},
		{input: "", want: "", bad: false},
		{input: "\"bad", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := RecordOffsets(c.input)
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
