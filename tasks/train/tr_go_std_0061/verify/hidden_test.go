package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalCommentMarks(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "package p\n/*TODO! TODO again*/\n// skip\nvar Q=\"TODO\"", want: "1", bad: false},
		{input: "package p\n// ΩTODO\n// TODO2\n// TODO_\nvar X=0", want: "0", bad: false},
		{input: "package p\n// TODO\nvar Q=1", want: "1", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := CommentMarks(c.input)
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
type stopCommentMarksWriter struct{}

func (stopCommentMarksWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularCommentMarksIO(t *testing.T) {
	data := []byte{112, 97, 99, 107, 97, 103, 101, 32, 112, 10, 47, 42, 84, 79, 68, 79, 33, 32, 84, 79, 68, 79, 32, 97, 103, 97, 105, 110, 42, 47, 10, 47, 47, 32, 115, 107, 105, 112, 10, 118, 97, 114, 32, 81, 61, 34, 84, 79, 68, 79, 34}
	var err error
	var out bytes.Buffer
	err = ConvertCommentMarks(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "1" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertCommentMarks(strings.NewReader(string(data)), stopCommentMarksWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
