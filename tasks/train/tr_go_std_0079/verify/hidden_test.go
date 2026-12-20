package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalWeightedPivot(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "-10:2 0:2 7:1", want: "0", bad: false},
		{input: "9:1 3:1 3:1 1:1", want: "3", bad: false},
		{input: "1:999999 2:2", want: "", bad: true},
		{input: "1:1 x:2", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := WeightedPivot(c.input)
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
type stopWeightedPivotWriter struct{}

func (stopWeightedPivotWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularWeightedPivotIO(t *testing.T) {
	data := []byte{45, 49, 48, 58, 50, 32, 48, 58, 50, 32, 55, 58, 49}
	var err error
	var out bytes.Buffer
	err = ConvertWeightedPivot(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "0" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertWeightedPivot(strings.NewReader(string(data)), stopWeightedPivotWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
