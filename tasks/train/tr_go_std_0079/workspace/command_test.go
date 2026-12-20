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
func TestWeightedPivotAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runWeightedPivot(nil, strings.NewReader("90:1 10:1"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "10" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestWeightedPivotBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runWeightedPivot([]string{"--args", "90:1 10:1", "90:1 10:1"}, strings.NewReader("ignored"), &output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "10"+"\n"+"10" {
		t.Fatalf("two arguments: %q", got)
	}
}
func TestWeightedPivotRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runWeightedPivot([]string{"--missing-argument-mode"}, strings.NewReader("90:1 10:1"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedWeightedPivotWriter struct{}

func (rejectedWeightedPivotWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestWeightedPivotPropagatesOutputFailure(t *testing.T) {
	if err := runWeightedPivot(nil, strings.NewReader("90:1 10:1"), rejectedWeightedPivotWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
