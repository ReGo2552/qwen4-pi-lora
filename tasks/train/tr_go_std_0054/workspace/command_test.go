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
func TestMappedPositionAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runMappedPosition(nil, strings.NewReader("{\"Files\":{\"x.go\":\"package p\\n//line page.go:40:1\\nvar Tint int\\n\"},\"At\":\"x.go\",\"Key\":\"Tint\"}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "40:5" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestMappedPositionBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runMappedPosition([]string{"-check", "-value", "{\"Files\":{\"x.go\":\"package p\\n//line page.go:40:1\\nvar Tint int\\n\"},\"At\":\"x.go\",\"Key\":\"Tint\"}"}, strings.NewReader("ignored"), &output); err != nil || output.Len() != 0 {
		t.Fatalf("check: %q, %v", output.Bytes(), err)
	}
	if err := runMappedPosition([]string{"-value", "{\"Files\":{\"x.go\":\"package p\\n//line page.go:40:1\\nvar Tint int\\n\"},\"At\":\"x.go\",\"Key\":\"Tint\"}"}, strings.NewReader("ignored"), &output); err != nil || output.String() != "40:5" {
		t.Fatalf("literal: %q, %v", output.String(), err)
	}
}
func TestMappedPositionRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runMappedPosition([]string{"--missing-argument-mode"}, strings.NewReader("{\"Files\":{\"x.go\":\"package p\\n//line page.go:40:1\\nvar Tint int\\n\"},\"At\":\"x.go\",\"Key\":\"Tint\"}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedMappedPositionWriter struct{}

func (rejectedMappedPositionWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestMappedPositionPropagatesOutputFailure(t *testing.T) {
	if err := runMappedPosition(nil, strings.NewReader("{\"Files\":{\"x.go\":\"package p\\n//line page.go:40:1\\nvar Tint int\\n\"},\"At\":\"x.go\",\"Key\":\"Tint\"}"), rejectedMappedPositionWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
