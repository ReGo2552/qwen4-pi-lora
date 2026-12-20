package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalPosterShape(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "iVBORw0KGgoAAAANSUhEUgAAAAIAAAAHCAIAAACtGQvAAAAAFUlEQVR4nGNkYGhgYGBgYmBgII4CABiIAI4MSwc/AAAAAElFTkSuQmCC", want: "2x7 portrait", bad: false},
		{input: "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAIAAACQd1PeAAAADElEQVR4nGNgYGgAAACEAIHJde6SAAAAAElFTkSuQmCC", want: "1x1 square", bad: false},
		{input: "iVBORw0KGgo=", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := PosterShape(c.input)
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
type stopPosterShapeWriter struct{}

func (stopPosterShapeWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularPosterShapeIO(t *testing.T) {
	data := []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 2, 0, 0, 0, 7, 8, 2, 0, 0, 0, 173, 25, 11, 192, 0, 0, 0, 21, 73, 68, 65, 84, 120, 156, 99, 100, 96, 104, 96, 96, 96, 96, 98, 96, 96, 32, 142, 2, 0, 24, 136, 0, 142, 12, 75, 7, 63, 0, 0, 0, 0, 73, 69, 78, 68, 174, 66, 96, 130}
	var err error
	var out bytes.Buffer
	err = ConvertPosterShape(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "2x7 portrait" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertPosterShape(strings.NewReader(string(data)), stopPosterShapeWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
