package main

import (
	"testing"
)

func TestPublishedLabelBatch(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"[\\\"ink\\\",\\\" \\\",\\\"paper\\\",\\\" ink \\\"]\"}", want: "207|1 201\n2 422\n3 201\n4 409", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"[]\"}", want: "207|", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"{}\"}", want: "400|", bad: false},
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
