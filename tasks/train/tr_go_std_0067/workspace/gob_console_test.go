package main

import (
	"testing"
)

func TestPublishedConsoleGob(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "KH8DAQEERGlhbAH/gAABAwEETmFtZQEMAAEBTgEEAAEDTGl0AQIAAAAO/4ABBWZyb250ARIBAQAJ/4ABBGJhY2sA", want: "front:9:on\nback:0:off", bad: false},
		{input: "KH8DAQEERGlhbAH/gAABAwEETmFtZQEMAAEBTgEEAAEDTGl0AQIAAAAI/4ABAVgBAgAF/4ACBAA=", want: "X:1:off\n:2:off", bad: false},
		{input: "", want: "", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ConsoleGob(c.input)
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
