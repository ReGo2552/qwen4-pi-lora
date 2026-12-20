package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalMeshTopology(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "OFF\n4 4 0\n0 0 0\n1 0 0\n2 0 0\n3 0 0\n3 0 1 2\n3 0 3 1\n3 1 3 2\n3 0 2 3\n", want: "edges=6 chi=2", bad: false},
		{input: "OFF\n2 0 0\n0 0 0\n1 0 0\n", want: "edges=0 chi=2", bad: false},
		{input: "OFF\n4 1 0\n0 0 0\n1 0 0\n2 0 0\n3 0 0\n4 0 1 2 3\n", want: "edges=4 chi=1", bad: false},
		{input: "OFF\n3 1 0\n0 0 0\n1 0 0\n2 0 0\n3 0 1 1\n", want: "", bad: true},
		{input: "OFF\n1 0 0\nNaN 0 0", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := MeshTopology(c.input)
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
type stopMeshTopologyWriter struct{}

func (stopMeshTopologyWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularMeshTopologyIO(t *testing.T) {
	data := []byte{79, 70, 70, 10, 52, 32, 52, 32, 48, 10, 48, 32, 48, 32, 48, 10, 49, 32, 48, 32, 48, 10, 50, 32, 48, 32, 48, 10, 51, 32, 48, 32, 48, 10, 51, 32, 48, 32, 49, 32, 50, 10, 51, 32, 48, 32, 51, 32, 49, 10, 51, 32, 49, 32, 51, 32, 50, 10, 51, 32, 48, 32, 50, 32, 51, 10}
	var err error
	var out bytes.Buffer
	err = ConvertMeshTopology(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "edges=6 chi=2" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertMeshTopology(strings.NewReader(string(data)), stopMeshTopologyWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
