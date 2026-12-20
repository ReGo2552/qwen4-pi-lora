package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalProfileStates(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "goroutine 4 [sleep]:\n  goroutine 9 [fake]:\ngoroutine 7 [sleep, extra]:", want: "sleep=2", bad: false},
		{input: "goroutine 1 [IO wait]:\r\ngoroutine 2 [runnable]:", want: "IO wait=1\nrunnable=1", bad: false},
		{input: "goroutine 2 [a]:\ngoroutine 02 [b]:", want: "", bad: true},
		{input: "no samples yet", want: "", bad: false},
		{input: "goroutine 3 [, 1 minute]:", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ProfileStates(c.input)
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
type stopProfileStatesWriter struct{}

func (stopProfileStatesWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularProfileStatesIO(t *testing.T) {
	data := []byte{103, 111, 114, 111, 117, 116, 105, 110, 101, 32, 52, 32, 91, 115, 108, 101, 101, 112, 93, 58, 10, 32, 32, 103, 111, 114, 111, 117, 116, 105, 110, 101, 32, 57, 32, 91, 102, 97, 107, 101, 93, 58, 10, 103, 111, 114, 111, 117, 116, 105, 110, 101, 32, 55, 32, 91, 115, 108, 101, 101, 112, 44, 32, 101, 120, 116, 114, 97, 93, 58}
	var err error
	var out bytes.Buffer
	err = ConvertProfileStates(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "sleep=2" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertProfileStates(strings.NewReader(string(data)), stopProfileStatesWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
