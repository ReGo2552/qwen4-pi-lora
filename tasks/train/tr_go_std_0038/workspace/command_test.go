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
func TestEpisodeXMLAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runEpisodeXML(nil, strings.NewReader(" A \nB"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "<show><episode title=\"A\"></episode><episode title=\"B\"></episode></show>" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestEpisodeXMLBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runEpisodeXML([]string{"-check", "-value", " A \nB"}, strings.NewReader("ignored"), &output); err != nil || output.Len() != 0 {
		t.Fatalf("check: %q, %v", output.Bytes(), err)
	}
	if err := runEpisodeXML([]string{"-value", " A \nB"}, strings.NewReader("ignored"), &output); err != nil || output.String() != "<show><episode title=\"A\"></episode><episode title=\"B\"></episode></show>" {
		t.Fatalf("literal: %q, %v", output.String(), err)
	}
}
func TestEpisodeXMLRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runEpisodeXML([]string{"--missing-argument-mode"}, strings.NewReader(" A \nB"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedEpisodeXMLWriter struct{}

func (rejectedEpisodeXMLWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestEpisodeXMLPropagatesOutputFailure(t *testing.T) {
	if err := runEpisodeXML(nil, strings.NewReader(" A \nB"), rejectedEpisodeXMLWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
