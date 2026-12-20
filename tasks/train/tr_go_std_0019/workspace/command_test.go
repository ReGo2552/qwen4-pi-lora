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
func TestFolioNumberAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runFolioNumber(nil, strings.NewReader("XLIX"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "49" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestFolioNumberBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runFolioNumber([]string{"--args", "XLIX", "XLIX"}, strings.NewReader("ignored"), &output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "49"+"\n"+"49" {
		t.Fatalf("two arguments: %q", got)
	}
}
func TestFolioNumberRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runFolioNumber([]string{"--missing-argument-mode"}, strings.NewReader("XLIX"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedFolioNumberWriter struct{}

func (rejectedFolioNumberWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestFolioNumberPropagatesOutputFailure(t *testing.T) {
	if err := runFolioNumber(nil, strings.NewReader("XLIX"), rejectedFolioNumberWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
