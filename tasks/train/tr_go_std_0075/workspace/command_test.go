package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"
)

func testLabel(i int, raw string) string {
	r := []rune(raw)
	if len(r) > 28 {
		r = r[:28]
	}
	return fmt.Sprintf("%02d/%s", i, string(r))
}
func TestMeshTopologyAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runMeshTopology(nil, strings.NewReader("OFF\n4 2 0\n0 0 0\n1 0 0\n2 0 0\n3 0 0\n3 0 1 2\n3 2 1 3\n"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "edges=5 chi=1" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestMeshTopologyBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runMeshTopology([]string{"--args", "OFF\n4 2 0\n0 0 0\n1 0 0\n2 0 0\n3 0 0\n3 0 1 2\n3 2 1 3\n", "OFF\n4 2 0\n0 0 0\n1 0 0\n2 0 0\n3 0 0\n3 0 1 2\n3 2 1 3\n"}, strings.NewReader("ignored"), &output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "edges=5 chi=1"+"\n"+"edges=5 chi=1" {
		t.Fatalf("two arguments: %q", got)
	}
}
func TestMeshTopologyRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runMeshTopology([]string{"--missing-argument-mode"}, strings.NewReader("OFF\n4 2 0\n0 0 0\n1 0 0\n2 0 0\n3 0 0\n3 0 1 2\n3 2 1 3\n"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedMeshTopologyWriter struct{}

func (rejectedMeshTopologyWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestMeshTopologyPropagatesOutputFailure(t *testing.T) {
	if err := runMeshTopology(nil, strings.NewReader("OFF\n4 2 0\n0 0 0\n1 0 0\n2 0 0\n3 0 0\n3 0 1 2\n3 2 1 3\n"), rejectedMeshTopologyWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
