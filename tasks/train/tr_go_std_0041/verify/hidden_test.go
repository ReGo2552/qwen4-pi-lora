package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalLoopMillis(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "R0lGODlhAgABAIEAAAAFtAAAAAAAAAAAACH/C05FVFNDQVBFMi4wAwECAAAh+QQAAQAAACwAAAAAAgABAAAIBQABAAgIACH5BAEAAAEALAAAAAACAAEAgRkGswAAAAAAAAAAAAgFAAEACAgAIfkEAQsAAQAsAAAAAAIAAQCBMgeyAAAAAAAAAAAACAUAAQAICAA7", want: "120", bad: false},
		{input: "R0lGODlhAgABAIEAAAAFtAAAAAAAAAAAACH/C05FVFNDQVBFMi4wAwECAAAh+QQAAwAAACwAAAAAAgABAAAIBQABAAgIADs=", want: "30", bad: false},
		{input: "R0lGODlhAgABAIEAAAAFtAAAAAAAAAAAACH/C05FVFNDQVBFMi4wAwECAAAsAAAAAAIAAQAACAUAAQAICAAh+QQBBQABACwAAAAAAgABAIEZBrMAAAAAAAAAAAAIBQABAAgIADs=", want: "50", bad: false},
		{input: "R0lGODlh", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := LoopMillis(c.input)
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
type stopLoopMillisWriter struct{}

func (stopLoopMillisWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularLoopMillisIO(t *testing.T) {
	data := []byte{71, 73, 70, 56, 57, 97, 2, 0, 1, 0, 129, 0, 0, 0, 5, 180, 0, 0, 0, 0, 0, 0, 0, 0, 0, 33, 255, 11, 78, 69, 84, 83, 67, 65, 80, 69, 50, 46, 48, 3, 1, 2, 0, 0, 33, 249, 4, 0, 1, 0, 0, 0, 44, 0, 0, 0, 0, 2, 0, 1, 0, 0, 8, 5, 0, 1, 0, 8, 8, 0, 33, 249, 4, 1, 0, 0, 1, 0, 44, 0, 0, 0, 0, 2, 0, 1, 0, 129, 25, 6, 179, 0, 0, 0, 0, 0, 0, 0, 0, 0, 8, 5, 0, 1, 0, 8, 8, 0, 33, 249, 4, 1, 11, 0, 1, 0, 44, 0, 0, 0, 0, 2, 0, 1, 0, 129, 50, 7, 178, 0, 0, 0, 0, 0, 0, 0, 0, 0, 8, 5, 0, 1, 0, 8, 8, 0, 59}
	var err error
	var out bytes.Buffer
	err = ConvertLoopMillis(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "120" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertLoopMillis(strings.NewReader(string(data)), stopLoopMillisWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
