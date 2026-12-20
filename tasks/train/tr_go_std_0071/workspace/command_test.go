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
func TestRuleSegmentsAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runRuleSegments(nil, strings.NewReader("UlVMRQIAAgAH"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "2,5" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestRuleSegmentsBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runRuleSegments([]string{"--args", "UlVMRQIAAgAH", "UlVMRQIAAgAH"}, strings.NewReader("ignored"), &output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "2,5"+"\n"+"2,5" {
		t.Fatalf("two arguments: %q", got)
	}
}
func TestRuleSegmentsRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runRuleSegments([]string{"--missing-argument-mode"}, strings.NewReader("UlVMRQIAAgAH"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedRuleSegmentsWriter struct{}

func (rejectedRuleSegmentsWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestRuleSegmentsPropagatesOutputFailure(t *testing.T) {
	if err := runRuleSegments(nil, strings.NewReader("UlVMRQIAAgAH"), rejectedRuleSegmentsWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
