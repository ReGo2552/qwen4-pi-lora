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
func TestCoolingReplyAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runCoolingReply(nil, strings.NewReader("{\"Path\":\"/?now=100&ready=115\",\"Inspect\":[\"Retry-After\"]}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "503|15|cooling" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestCoolingReplyBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runCoolingReply([]string{"-check", "-value", "{\"Path\":\"/?now=100&ready=115\",\"Inspect\":[\"Retry-After\"]}"}, strings.NewReader("ignored"), &output); err != nil || output.Len() != 0 {
		t.Fatalf("check: %q, %v", output.Bytes(), err)
	}
	if err := runCoolingReply([]string{"-value", "{\"Path\":\"/?now=100&ready=115\",\"Inspect\":[\"Retry-After\"]}"}, strings.NewReader("ignored"), &output); err != nil || output.String() != "503|15|cooling" {
		t.Fatalf("literal: %q, %v", output.String(), err)
	}
}
func TestCoolingReplyRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runCoolingReply([]string{"--missing-argument-mode"}, strings.NewReader("{\"Path\":\"/?now=100&ready=115\",\"Inspect\":[\"Retry-After\"]}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedCoolingReplyWriter struct{}

func (rejectedCoolingReplyWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestCoolingReplyPropagatesOutputFailure(t *testing.T) {
	if err := runCoolingReply(nil, strings.NewReader("{\"Path\":\"/?now=100&ready=115\",\"Inspect\":[\"Retry-After\"]}"), rejectedCoolingReplyWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
