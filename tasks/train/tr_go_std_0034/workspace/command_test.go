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
func TestPanChannelAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runPanChannel(nil, strings.NewReader("{\"Path\":\"/\",\"Method\":\"PATCH\",\"Body\":\"{\\\"left\\\":0}\"}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "200|0/5" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestPanChannelBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runPanChannel([]string{"-check", "-value", "{\"Path\":\"/\",\"Method\":\"PATCH\",\"Body\":\"{\\\"left\\\":0}\"}"}, strings.NewReader("ignored"), &output); err != nil || output.Len() != 0 {
		t.Fatalf("check: %q, %v", output.Bytes(), err)
	}
	if err := runPanChannel([]string{"-value", "{\"Path\":\"/\",\"Method\":\"PATCH\",\"Body\":\"{\\\"left\\\":0}\"}"}, strings.NewReader("ignored"), &output); err != nil || output.String() != "200|0/5" {
		t.Fatalf("literal: %q, %v", output.String(), err)
	}
}
func TestPanChannelRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runPanChannel([]string{"--missing-argument-mode"}, strings.NewReader("{\"Path\":\"/\",\"Method\":\"PATCH\",\"Body\":\"{\\\"left\\\":0}\"}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedPanChannelWriter struct{}

func (rejectedPanChannelWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestPanChannelPropagatesOutputFailure(t *testing.T) {
	if err := runPanChannel(nil, strings.NewReader("{\"Path\":\"/\",\"Method\":\"PATCH\",\"Body\":\"{\\\"left\\\":0}\"}"), rejectedPanChannelWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
