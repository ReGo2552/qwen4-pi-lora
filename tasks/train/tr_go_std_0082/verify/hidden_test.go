package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalExactConst(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "-(1<<70)", want: "-1180591620717411303424", bad: false},
		{input: "5/2", want: "2", bad: false},
		{input: "1/0", want: "", bad: true},
		{input: "2==2", want: "", bad: true},
		{input: "notDefined", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ExactConst(c.input)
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

// STREAM
type stopExactConstWriter struct{}

func (stopExactConstWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularExactConstIO(t *testing.T) {
	data := []byte{45, 40, 49, 60, 60, 55, 48, 41}
	var err error
	var out bytes.Buffer
	err = ConvertExactConst(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "-1180591620717411303424" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertExactConst(strings.NewReader(string(data)), stopExactConstWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
