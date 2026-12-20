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
func TestTypeAliasIndexAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runTypeAliasIndex(nil, strings.NewReader("package p;type Cup string;type Mug = Cup"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "Mug" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestTypeAliasIndexBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runTypeAliasIndex([]string{"-check", "-value", "package p;type Cup string;type Mug = Cup"}, strings.NewReader("ignored"), &output); err != nil || output.Len() != 0 {
		t.Fatalf("check: %q, %v", output.Bytes(), err)
	}
	if err := runTypeAliasIndex([]string{"-value", "package p;type Cup string;type Mug = Cup"}, strings.NewReader("ignored"), &output); err != nil || output.String() != "Mug" {
		t.Fatalf("literal: %q, %v", output.String(), err)
	}
}
func TestTypeAliasIndexRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runTypeAliasIndex([]string{"--missing-argument-mode"}, strings.NewReader("package p;type Cup string;type Mug = Cup"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedTypeAliasIndexWriter struct{}

func (rejectedTypeAliasIndexWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestTypeAliasIndexPropagatesOutputFailure(t *testing.T) {
	if err := runTypeAliasIndex(nil, strings.NewReader("package p;type Cup string;type Mug = Cup"), rejectedTypeAliasIndexWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
