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
func TestVisibleInksAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runVisibleInks(nil, strings.NewReader("AQIDAQECA38="), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "1" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestVisibleInksBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runVisibleInks([]string{"-check", "-value", "AQIDAQECA38="}, strings.NewReader("ignored"), &output); err != nil || output.Len() != 0 {
		t.Fatalf("check: %q, %v", output.Bytes(), err)
	}
	if err := runVisibleInks([]string{"-value", "AQIDAQECA38="}, strings.NewReader("ignored"), &output); err != nil || output.String() != "1" {
		t.Fatalf("literal: %q, %v", output.String(), err)
	}
}
func TestVisibleInksRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runVisibleInks([]string{"--missing-argument-mode"}, strings.NewReader("AQIDAQECA38="), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedVisibleInksWriter struct{}

func (rejectedVisibleInksWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestVisibleInksPropagatesOutputFailure(t *testing.T) {
	if err := runVisibleInks(nil, strings.NewReader("AQIDAQECA38="), rejectedVisibleInksWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
