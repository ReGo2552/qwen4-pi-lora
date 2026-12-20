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
func TestPlotKeysAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runPlotKeys(nil, strings.NewReader("{\"b\":1,\"a\":2}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "a,b" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestPlotKeysBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runPlotKeys([]string{"--args", "{\"b\":1,\"a\":2}", "{\"b\":1,\"a\":2}"}, strings.NewReader("ignored"), &output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "a,b"+"\n"+"a,b" {
		t.Fatalf("two arguments: %q", got)
	}
}
func TestPlotKeysRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runPlotKeys([]string{"--missing-argument-mode"}, strings.NewReader("{\"b\":1,\"a\":2}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedPlotKeysWriter struct{}

func (rejectedPlotKeysWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestPlotKeysPropagatesOutputFailure(t *testing.T) {
	if err := runPlotKeys(nil, strings.NewReader("{\"b\":1,\"a\":2}"), rejectedPlotKeysWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
