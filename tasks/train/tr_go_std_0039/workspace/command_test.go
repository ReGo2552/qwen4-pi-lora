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
func TestSeparatedSizesAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runSeparatedSizes(nil, strings.NewReader("ab\u001ex"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "2,1" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestSeparatedSizesBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runSeparatedSizes([]string{"--args", "ab\u001ex", "ab\u001ex"}, strings.NewReader("ignored"), &output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "2,1"+"\n"+"2,1" {
		t.Fatalf("two arguments: %q", got)
	}
}
func TestSeparatedSizesRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runSeparatedSizes([]string{"--missing-argument-mode"}, strings.NewReader("ab\u001ex"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedSeparatedSizesWriter struct{}

func (rejectedSeparatedSizesWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestSeparatedSizesPropagatesOutputFailure(t *testing.T) {
	if err := runSeparatedSizes(nil, strings.NewReader("ab\u001ex"), rejectedSeparatedSizesWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
