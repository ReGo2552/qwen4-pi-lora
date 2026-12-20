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
func TestSwatchInflateAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runSwatchInflate(nil, strings.NewReader("eLtYOhAegwpCFAIAI6cFIA=="), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "cobalt swatch" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestSwatchInflateBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runSwatchInflate([]string{"--args", "eLtYOhAegwpCFAIAI6cFIA==", "eLtYOhAegwpCFAIAI6cFIA=="}, strings.NewReader("ignored"), &output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "cobalt swatch"+"\n"+"cobalt swatch" {
		t.Fatalf("two arguments: %q", got)
	}
}
func TestSwatchInflateRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runSwatchInflate([]string{"--missing-argument-mode"}, strings.NewReader("eLtYOhAegwpCFAIAI6cFIA=="), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedSwatchInflateWriter struct{}

func (rejectedSwatchInflateWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestSwatchInflatePropagatesOutputFailure(t *testing.T) {
	if err := runSwatchInflate(nil, strings.NewReader("eLtYOhAegwpCFAIAI6cFIA=="), rejectedSwatchInflateWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
