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
func TestClipTranscriptAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runClipTranscript(nil, strings.NewReader("{\"Files\":{\"takes/v2.low.flac\":\"\",\"takes/v2.low.vtt\":\"second\"},\"At\":\"takes/v2.low.flac\",\"Key\":\"\"}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "second" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestClipTranscriptBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runClipTranscript([]string{"-check", "-value", "{\"Files\":{\"takes/v2.low.flac\":\"\",\"takes/v2.low.vtt\":\"second\"},\"At\":\"takes/v2.low.flac\",\"Key\":\"\"}"}, strings.NewReader("ignored"), &output); err != nil || output.Len() != 0 {
		t.Fatalf("check: %q, %v", output.Bytes(), err)
	}
	if err := runClipTranscript([]string{"-value", "{\"Files\":{\"takes/v2.low.flac\":\"\",\"takes/v2.low.vtt\":\"second\"},\"At\":\"takes/v2.low.flac\",\"Key\":\"\"}"}, strings.NewReader("ignored"), &output); err != nil || output.String() != "second" {
		t.Fatalf("literal: %q, %v", output.String(), err)
	}
}
func TestClipTranscriptRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runClipTranscript([]string{"--missing-argument-mode"}, strings.NewReader("{\"Files\":{\"takes/v2.low.flac\":\"\",\"takes/v2.low.vtt\":\"second\"},\"At\":\"takes/v2.low.flac\",\"Key\":\"\"}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedClipTranscriptWriter struct{}

func (rejectedClipTranscriptWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestClipTranscriptPropagatesOutputFailure(t *testing.T) {
	if err := runClipTranscript(nil, strings.NewReader("{\"Files\":{\"takes/v2.low.flac\":\"\",\"takes/v2.low.vtt\":\"second\"},\"At\":\"takes/v2.low.flac\",\"Key\":\"\"}"), rejectedClipTranscriptWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
