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
func TestSignedMeterAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runSignedMeter(nil, strings.NewReader("AAEC"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "0;-1;1" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestSignedMeterBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runSignedMeter([]string{"-check", "-value", "AAEC"}, strings.NewReader("ignored"), &output); err != nil || output.Len() != 0 {
		t.Fatalf("check: %q, %v", output.Bytes(), err)
	}
	if err := runSignedMeter([]string{"-value", "AAEC"}, strings.NewReader("ignored"), &output); err != nil || output.String() != "0;-1;1" {
		t.Fatalf("literal: %q, %v", output.String(), err)
	}
}
func TestSignedMeterRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runSignedMeter([]string{"--missing-argument-mode"}, strings.NewReader("AAEC"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedSignedMeterWriter struct{}

func (rejectedSignedMeterWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestSignedMeterPropagatesOutputFailure(t *testing.T) {
	if err := runSignedMeter(nil, strings.NewReader("AAEC"), rejectedSignedMeterWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
