package main

import (
	"testing"
)

func TestPublishedARMembers(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "ITxhcmNoPgphLyAgICAgICAgICAgICAgMCAgICAgICAgICAgMCAgICAgMCAgICAgMTAwNjQ0ICAzICAgICAgICAgYAoxMjMKYi8gICAgICAgICAgICAgIDAgICAgICAgICAgIDAgICAgIDAgICAgIDEwMDY0NCAgMSAgICAgICAgIGAKeAo=", want: "a,b", bad: false},
		{input: "ITxhcmNoPgo=", want: "", bad: false},
		{input: "d3Jvbmc=", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ARMembers(c.input)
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
