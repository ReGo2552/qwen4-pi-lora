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
func TestCabinetHelpAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runCabinetHelp(nil, strings.NewReader("{\"Files\":{\"doc/index.txt\":\"fallback\"},\"At\":\"doc\",\"Key\":\"ink\"}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "fallback" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestCabinetHelpBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runCabinetHelp([]string{"-check", "-value", "{\"Files\":{\"doc/index.txt\":\"fallback\"},\"At\":\"doc\",\"Key\":\"ink\"}"}, strings.NewReader("ignored"), &output); err != nil || output.Len() != 0 {
		t.Fatalf("check: %q, %v", output.Bytes(), err)
	}
	if err := runCabinetHelp([]string{"-value", "{\"Files\":{\"doc/index.txt\":\"fallback\"},\"At\":\"doc\",\"Key\":\"ink\"}"}, strings.NewReader("ignored"), &output); err != nil || output.String() != "fallback" {
		t.Fatalf("literal: %q, %v", output.String(), err)
	}
}
func TestCabinetHelpRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runCabinetHelp([]string{"--missing-argument-mode"}, strings.NewReader("{\"Files\":{\"doc/index.txt\":\"fallback\"},\"At\":\"doc\",\"Key\":\"ink\"}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedCabinetHelpWriter struct{}

func (rejectedCabinetHelpWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestCabinetHelpPropagatesOutputFailure(t *testing.T) {
	if err := runCabinetHelp(nil, strings.NewReader("{\"Files\":{\"doc/index.txt\":\"fallback\"},\"At\":\"doc\",\"Key\":\"ink\"}"), rejectedCabinetHelpWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
