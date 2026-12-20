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
func TestBenchColumnsAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runBenchColumns(nil, strings.NewReader("goarch: amd64\nBenchmarkInk-4 500 2 B/op 8.50 ns/op"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "BenchmarkInk-4=8.50" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestBenchColumnsBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runBenchColumns([]string{"-check", "-value", "goarch: amd64\nBenchmarkInk-4 500 2 B/op 8.50 ns/op"}, strings.NewReader("ignored"), &output); err != nil || output.Len() != 0 {
		t.Fatalf("check: %q, %v", output.Bytes(), err)
	}
	if err := runBenchColumns([]string{"-value", "goarch: amd64\nBenchmarkInk-4 500 2 B/op 8.50 ns/op"}, strings.NewReader("ignored"), &output); err != nil || output.String() != "BenchmarkInk-4=8.50" {
		t.Fatalf("literal: %q, %v", output.String(), err)
	}
}
func TestBenchColumnsRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runBenchColumns([]string{"--missing-argument-mode"}, strings.NewReader("goarch: amd64\nBenchmarkInk-4 500 2 B/op 8.50 ns/op"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedBenchColumnsWriter struct{}

func (rejectedBenchColumnsWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestBenchColumnsPropagatesOutputFailure(t *testing.T) {
	if err := runBenchColumns(nil, strings.NewReader("goarch: amd64\nBenchmarkInk-4 500 2 B/op 8.50 ns/op"), rejectedBenchColumnsWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
