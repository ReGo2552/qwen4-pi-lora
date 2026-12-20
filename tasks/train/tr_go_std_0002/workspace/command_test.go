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
func TestLoomPeriodAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runLoomPeriod(nil, strings.NewReader("red blue red blue"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "red blue" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestLoomPeriodBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runLoomPeriod([]string{"-check", "-value", "red blue red blue"}, strings.NewReader("ignored"), &output); err != nil || output.Len() != 0 {
		t.Fatalf("check: %q, %v", output.Bytes(), err)
	}
	if err := runLoomPeriod([]string{"-value", "red blue red blue"}, strings.NewReader("ignored"), &output); err != nil || output.String() != "red blue" {
		t.Fatalf("literal: %q, %v", output.String(), err)
	}
}
func TestLoomPeriodRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runLoomPeriod([]string{"--missing-argument-mode"}, strings.NewReader("red blue red blue"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedLoomPeriodWriter struct{}

func (rejectedLoomPeriodWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestLoomPeriodPropagatesOutputFailure(t *testing.T) {
	if err := runLoomPeriod(nil, strings.NewReader("red blue red blue"), rejectedLoomPeriodWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
