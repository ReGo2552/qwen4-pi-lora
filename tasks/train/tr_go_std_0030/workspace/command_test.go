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
func TestRouteOptionsAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runRouteOptions(nil, strings.NewReader("{\"Path\":\"/ink\",\"Method\":\"OPTIONS\",\"Inspect\":[\"Allow\"]}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "204|GET, OPTIONS|" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestRouteOptionsBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runRouteOptions([]string{"-check", "-value", "{\"Path\":\"/ink\",\"Method\":\"OPTIONS\",\"Inspect\":[\"Allow\"]}"}, strings.NewReader("ignored"), &output); err != nil || output.Len() != 0 {
		t.Fatalf("check: %q, %v", output.Bytes(), err)
	}
	if err := runRouteOptions([]string{"-value", "{\"Path\":\"/ink\",\"Method\":\"OPTIONS\",\"Inspect\":[\"Allow\"]}"}, strings.NewReader("ignored"), &output); err != nil || output.String() != "204|GET, OPTIONS|" {
		t.Fatalf("literal: %q, %v", output.String(), err)
	}
}
func TestRouteOptionsRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runRouteOptions([]string{"--missing-argument-mode"}, strings.NewReader("{\"Path\":\"/ink\",\"Method\":\"OPTIONS\",\"Inspect\":[\"Allow\"]}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedRouteOptionsWriter struct{}

func (rejectedRouteOptionsWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestRouteOptionsPropagatesOutputFailure(t *testing.T) {
	if err := runRouteOptions(nil, strings.NewReader("{\"Path\":\"/ink\",\"Method\":\"OPTIONS\",\"Inspect\":[\"Allow\"]}"), rejectedRouteOptionsWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
