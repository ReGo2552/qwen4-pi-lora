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
func TestRosePointAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runRosePoint(nil, strings.NewReader("23"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "NE" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestRosePointBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runRosePoint([]string{"-check", "-value", "23"}, strings.NewReader("ignored"), &output); err != nil || output.Len() != 0 {
		t.Fatalf("check: %q, %v", output.Bytes(), err)
	}
	if err := runRosePoint([]string{"-value", "23"}, strings.NewReader("ignored"), &output); err != nil || output.String() != "NE" {
		t.Fatalf("literal: %q, %v", output.String(), err)
	}
}
func TestRosePointRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runRosePoint([]string{"--missing-argument-mode"}, strings.NewReader("23"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedRosePointWriter struct{}

func (rejectedRosePointWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestRosePointPropagatesOutputFailure(t *testing.T) {
	if err := runRosePoint(nil, strings.NewReader("23"), rejectedRosePointWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
