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
func TestReelMarksAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runReelMarks(nil, strings.NewReader("....|.::.|::::"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "0,2,4" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestReelMarksBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runReelMarks([]string{"-check", "-value", "....|.::.|::::"}, strings.NewReader("ignored"), &output); err != nil || output.Len() != 0 {
		t.Fatalf("check: %q, %v", output.Bytes(), err)
	}
	if err := runReelMarks([]string{"-value", "....|.::.|::::"}, strings.NewReader("ignored"), &output); err != nil || output.String() != "0,2,4" {
		t.Fatalf("literal: %q, %v", output.String(), err)
	}
}
func TestReelMarksRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runReelMarks([]string{"--missing-argument-mode"}, strings.NewReader("....|.::.|::::"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedReelMarksWriter struct{}

func (rejectedReelMarksWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestReelMarksPropagatesOutputFailure(t *testing.T) {
	if err := runReelMarks(nil, strings.NewReader("....|.::.|::::"), rejectedReelMarksWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
