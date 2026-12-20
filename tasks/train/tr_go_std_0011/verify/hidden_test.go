package main

import (
	"testing"
)

func TestExternalLabelBatch(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"[\\\"\\\",\\\"A\\\",\\\"a\\\",\\\"A\\\",\\\"B\\\"]\"}", want: "207|1 422\n2 201\n3 201\n4 409\n5 201", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"null\"}", want: "400|", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"GET\",\"Body\":\"[\\\"z\\\"]\"}", want: "405|", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"[\\\"q\\\",7]\"}", want: "400|", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := LabelBatch(c.input)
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
