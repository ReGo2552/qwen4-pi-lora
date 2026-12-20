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
func TestFiniteMinAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runFiniteMin(nil, strings.NewReader("AAAAQAAAgD8="), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "2:1" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestFiniteMinBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runFiniteMin([]string{"-check", "-value", "AAAAQAAAgD8="}, strings.NewReader("ignored"), &output); err != nil || output.Len() != 0 {
		t.Fatalf("check: %q, %v", output.Bytes(), err)
	}
	if err := runFiniteMin([]string{"-value", "AAAAQAAAgD8="}, strings.NewReader("ignored"), &output); err != nil || output.String() != "2:1" {
		t.Fatalf("literal: %q, %v", output.String(), err)
	}
}
func TestFiniteMinRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runFiniteMin([]string{"--missing-argument-mode"}, strings.NewReader("AAAAQAAAgD8="), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedFiniteMinWriter struct{}

func (rejectedFiniteMinWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestFiniteMinPropagatesOutputFailure(t *testing.T) {
	if err := runFiniteMin(nil, strings.NewReader("AAAAQAAAgD8="), rejectedFiniteMinWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
