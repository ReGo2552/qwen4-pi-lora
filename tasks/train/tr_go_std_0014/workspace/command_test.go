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
func TestFoldPointAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runFoldPoint(nil, strings.NewReader("10|6|10"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "2" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestFoldPointBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runFoldPoint([]string{"-check", "-value", "10|6|10"}, strings.NewReader("ignored"), &output); err != nil || output.Len() != 0 {
		t.Fatalf("check: %q, %v", output.Bytes(), err)
	}
	if err := runFoldPoint([]string{"-value", "10|6|10"}, strings.NewReader("ignored"), &output); err != nil || output.String() != "2" {
		t.Fatalf("literal: %q, %v", output.String(), err)
	}
}
func TestFoldPointRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runFoldPoint([]string{"--missing-argument-mode"}, strings.NewReader("10|6|10"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedFoldPointWriter struct{}

func (rejectedFoldPointWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestFoldPointPropagatesOutputFailure(t *testing.T) {
	if err := runFoldPoint(nil, strings.NewReader("10|6|10"), rejectedFoldPointWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
