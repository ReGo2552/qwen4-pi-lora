package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalRuleSegments(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "UlVMRQMAAQEAAQE=", want: "1,255,1", bad: false},
		{input: "UlVMRQIAAQAB", want: "", bad: true},
		{input: "UlVMRQEA", want: "", bad: true},
		{input: "Tk9QRQA=", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := RuleSegments(c.input)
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
type stopRuleSegmentsWriter struct{}

func (stopRuleSegmentsWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularRuleSegmentsIO(t *testing.T) {
	data := []byte{82, 85, 76, 69, 3, 0, 1, 1, 0, 1, 1}
	var err error
	var out bytes.Buffer
	err = ConvertRuleSegments(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "1,255,1" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertRuleSegments(strings.NewReader(string(data)), stopRuleSegmentsWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
