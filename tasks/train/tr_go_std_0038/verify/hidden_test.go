package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalEpisodeXML(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "R & D\nR & D", want: "<show><episode title=\"R &amp; D\"></episode><episode title=\"R &amp; D\"></episode></show>", bad: false},
		{input: " <x> ", want: "<show><episode title=\"&lt;x&gt;\"></episode></show>", bad: false},
		{input: "  \n", want: "<show></show>", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := EpisodeXML(c.input)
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
type stopEpisodeXMLWriter struct{}

func (stopEpisodeXMLWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularEpisodeXMLIO(t *testing.T) {
	data := []byte{82, 32, 38, 32, 68, 10, 82, 32, 38, 32, 68}
	var err error
	var out bytes.Buffer
	err = ConvertEpisodeXML(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "<show><episode title=\"R &amp; D\"></episode><episode title=\"R &amp; D\"></episode></show>" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertEpisodeXML(strings.NewReader(string(data)), stopEpisodeXMLWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
