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
func TestPrintGutterAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runPrintGutter(nil, strings.NewReader("100 12 1"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "12:100" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestPrintGutterBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runPrintGutter([]string{"--args", "100 12 1", "100 12 1"}, strings.NewReader("ignored"), &output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "12:100"+"\n"+"12:100" {
		t.Fatalf("two arguments: %q", got)
	}
}
func TestPrintGutterRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runPrintGutter([]string{"--missing-argument-mode"}, strings.NewReader("100 12 1"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedPrintGutterWriter struct{}

func (rejectedPrintGutterWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestPrintGutterPropagatesOutputFailure(t *testing.T) {
	if err := runPrintGutter(nil, strings.NewReader("100 12 1"), rejectedPrintGutterWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
