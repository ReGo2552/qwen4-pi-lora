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
func TestOffcutAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runOffcut(nil, strings.NewReader("20 2 | 9 9"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "0" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestOffcutBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runOffcut([]string{"-check", "-value", "20 2 | 9 9"}, strings.NewReader("ignored"), &output); err != nil || output.Len() != 0 {
		t.Fatalf("check: %q, %v", output.Bytes(), err)
	}
	if err := runOffcut([]string{"-value", "20 2 | 9 9"}, strings.NewReader("ignored"), &output); err != nil || output.String() != "0" {
		t.Fatalf("literal: %q, %v", output.String(), err)
	}
}
func TestOffcutRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runOffcut([]string{"--missing-argument-mode"}, strings.NewReader("20 2 | 9 9"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedOffcutWriter struct{}

func (rejectedOffcutWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestOffcutPropagatesOutputFailure(t *testing.T) {
	if err := runOffcut(nil, strings.NewReader("20 2 | 9 9"), rejectedOffcutWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
