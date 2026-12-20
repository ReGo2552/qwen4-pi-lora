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
func TestExactConstAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runExactConst(nil, strings.NewReader("1<<80"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "1208925819614629174706176" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestExactConstBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runExactConst([]string{"-check", "-value", "1<<80"}, strings.NewReader("ignored"), &output); err != nil || output.Len() != 0 {
		t.Fatalf("check: %q, %v", output.Bytes(), err)
	}
	if err := runExactConst([]string{"-value", "1<<80"}, strings.NewReader("ignored"), &output); err != nil || output.String() != "1208925819614629174706176" {
		t.Fatalf("literal: %q, %v", output.String(), err)
	}
}
func TestExactConstRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runExactConst([]string{"--missing-argument-mode"}, strings.NewReader("1<<80"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedExactConstWriter struct{}

func (rejectedExactConstWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestExactConstPropagatesOutputFailure(t *testing.T) {
	if err := runExactConst(nil, strings.NewReader("1<<80"), rejectedExactConstWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
