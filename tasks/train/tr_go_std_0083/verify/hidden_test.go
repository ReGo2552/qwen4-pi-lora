package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalTestOutcomes(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Action\":\"run\",\"Test\":\"T\"}\n{\"Action\":\"skip\",\"Test\":\"Slow\"}\n{\"Action\":\"fail\",\"Test\":\"Broken\"}\n{\"Action\":\"fail\"}", want: "pass=0 fail=1 skip=1", bad: false},
		{input: "\n{\"Action\":\"output\",\"Test\":\"A\"}", want: "pass=0 fail=0 skip=0", bad: false},
		{input: "{\"Action\":\"pass\",\"Test\":\"T\"}\nnot-json", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := TestOutcomes(c.input)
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
type stopTestOutcomesWriter struct{}

func (stopTestOutcomesWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularTestOutcomesIO(t *testing.T) {
	data := []byte{123, 34, 65, 99, 116, 105, 111, 110, 34, 58, 34, 114, 117, 110, 34, 44, 34, 84, 101, 115, 116, 34, 58, 34, 84, 34, 125, 10, 123, 34, 65, 99, 116, 105, 111, 110, 34, 58, 34, 115, 107, 105, 112, 34, 44, 34, 84, 101, 115, 116, 34, 58, 34, 83, 108, 111, 119, 34, 125, 10, 123, 34, 65, 99, 116, 105, 111, 110, 34, 58, 34, 102, 97, 105, 108, 34, 44, 34, 84, 101, 115, 116, 34, 58, 34, 66, 114, 111, 107, 101, 110, 34, 125, 10, 123, 34, 65, 99, 116, 105, 111, 110, 34, 58, 34, 102, 97, 105, 108, 34, 125}
	var err error
	var out bytes.Buffer
	err = ConvertTestOutcomes(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "pass=0 fail=1 skip=1" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertTestOutcomes(strings.NewReader(string(data)), stopTestOutcomesWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
