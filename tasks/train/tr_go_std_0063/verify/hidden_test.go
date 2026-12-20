package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalWeekLabels(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "2018-12-31", want: "2019-W01", bad: false},
		{input: "2016-01-03", want: "2015-W53", bad: false},
		{input: "2016-01-04", want: "2016-W01", bad: false},
		{input: "", want: "", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := WeekLabels(c.input)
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
type stopWeekLabelsWriter struct{}

func (stopWeekLabelsWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularWeekLabelsIO(t *testing.T) {
	data := []byte{50, 48, 49, 56, 45, 49, 50, 45, 51, 49}
	var err error
	var out bytes.Buffer
	err = ConvertWeekLabels(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "2019-W01" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertWeekLabels(strings.NewReader(string(data)), stopWeekLabelsWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
