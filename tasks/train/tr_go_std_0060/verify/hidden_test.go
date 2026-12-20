package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalSpelledPath(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "/a%20b", want: "/a%20b", bad: false},
		{input: "/x%2fy?", want: "/x%2fy", bad: false},
		{input: "/й", want: "/%D0%B9", bad: false},
		{input: "folder/a", want: "", bad: true},
		{input: "/%zz", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := SpelledPath(c.input)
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
type stopSpelledPathWriter struct{}

func (stopSpelledPathWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularSpelledPathIO(t *testing.T) {
	data := []byte{47, 97, 37, 50, 48, 98}
	var err error
	var out bytes.Buffer
	err = ConvertSpelledPath(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "/a%20b" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertSpelledPath(strings.NewReader(string(data)), stopSpelledPathWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
