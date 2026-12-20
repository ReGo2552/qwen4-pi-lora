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
func TestTailRowsAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runTailRows(nil, strings.NewReader("{\"Files\":{\"r\":\"a\\nb\\n\"},\"At\":\"r\",\"Key\":\"1\"}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "b\n" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestTailRowsBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runTailRows([]string{"--args", "{\"Files\":{\"r\":\"a\\nb\\n\"},\"At\":\"r\",\"Key\":\"1\"}", "{\"Files\":{\"r\":\"a\\nb\\n\"},\"At\":\"r\",\"Key\":\"1\"}"}, strings.NewReader("ignored"), &output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "b\n"+"\n"+"b\n" {
		t.Fatalf("two arguments: %q", got)
	}
}
func TestTailRowsRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runTailRows([]string{"--missing-argument-mode"}, strings.NewReader("{\"Files\":{\"r\":\"a\\nb\\n\"},\"At\":\"r\",\"Key\":\"1\"}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedTailRowsWriter struct{}

func (rejectedTailRowsWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestTailRowsPropagatesOutputFailure(t *testing.T) {
	if err := runTailRows(nil, strings.NewReader("{\"Files\":{\"r\":\"a\\nb\\n\"},\"At\":\"r\",\"Key\":\"1\"}"), rejectedTailRowsWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
