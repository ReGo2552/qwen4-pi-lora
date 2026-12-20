package main

import (
	"testing"
)

func TestPublishedMeshTopology(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "OFF\n4 2 0\n0 0 0\n1 0 0\n2 0 0\n3 0 0\n3 0 1 2\n3 2 1 3\n", want: "edges=5 chi=1", bad: false},
		{input: "OFF\n3 1 0\n0 0 0\n1 0 0\n2 0 0\n3 0 1 2\n", want: "edges=3 chi=1", bad: false},
		{input: "OFF\n2 1 0\n0 0 0\n1 0 0\n3 0 1 4\n", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := MeshTopology(c.input)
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
