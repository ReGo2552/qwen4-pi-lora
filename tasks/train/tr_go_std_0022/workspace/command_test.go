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
func TestQuiltRowAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runQuiltRow(nil, strings.NewReader("4"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "1 4 6 4 1" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestQuiltRowBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runQuiltRow([]string{"-check", "-value", "4"}, strings.NewReader("ignored"), &output); err != nil || output.Len() != 0 {
		t.Fatalf("check: %q, %v", output.Bytes(), err)
	}
	if err := runQuiltRow([]string{"-value", "4"}, strings.NewReader("ignored"), &output); err != nil || output.String() != "1 4 6 4 1" {
		t.Fatalf("literal: %q, %v", output.String(), err)
	}
}
func TestQuiltRowRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runQuiltRow([]string{"--missing-argument-mode"}, strings.NewReader("4"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedQuiltRowWriter struct{}

func (rejectedQuiltRowWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestQuiltRowPropagatesOutputFailure(t *testing.T) {
	if err := runQuiltRow(nil, strings.NewReader("4"), rejectedQuiltRowWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
