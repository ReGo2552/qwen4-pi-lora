package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalMessageEntries(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "msgstr \"a\\n\"\n\"b\"\n\nmsgstr \"\"", want: "[\"a\\nb\",\"\"]", bad: false},
		{input: "", want: "[]", bad: false},
		{input: "msgid \"x\"", want: "", bad: true},
		{input: "msgstr \"\\q\"", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := MessageEntries(c.input)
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
type stopMessageEntriesWriter struct{}

func (stopMessageEntriesWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularMessageEntriesIO(t *testing.T) {
	data := []byte{109, 115, 103, 115, 116, 114, 32, 34, 97, 92, 110, 34, 10, 34, 98, 34, 10, 10, 109, 115, 103, 115, 116, 114, 32, 34, 34}
	var err error
	var out bytes.Buffer
	err = ConvertMessageEntries(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "[\"a\\nb\",\"\"]" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertMessageEntries(strings.NewReader(string(data)), stopMessageEntriesWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
