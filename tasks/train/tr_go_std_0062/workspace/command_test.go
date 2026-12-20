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
func TestLabelLZWAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runLabelLZW(nil, strings.NewReader("gBBIRDgI"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "ABC" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestLabelLZWBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runLabelLZW([]string{"-check", "-value", "gBBIRDgI"}, strings.NewReader("ignored"), &output); err != nil || output.Len() != 0 {
		t.Fatalf("check: %q, %v", output.Bytes(), err)
	}
	if err := runLabelLZW([]string{"-value", "gBBIRDgI"}, strings.NewReader("ignored"), &output); err != nil || output.String() != "ABC" {
		t.Fatalf("literal: %q, %v", output.String(), err)
	}
}
func TestLabelLZWRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runLabelLZW([]string{"--missing-argument-mode"}, strings.NewReader("gBBIRDgI"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedLabelLZWWriter struct{}

func (rejectedLabelLZWWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestLabelLZWPropagatesOutputFailure(t *testing.T) {
	if err := runLabelLZW(nil, strings.NewReader("gBBIRDgI"), rejectedLabelLZWWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
