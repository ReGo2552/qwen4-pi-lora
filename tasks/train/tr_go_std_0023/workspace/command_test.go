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
func TestTallyBarsAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runTallyBars(nil, strings.NewReader("||||/ ||"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "7" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestTallyBarsBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runTallyBars([]string{"--args", "||||/ ||", "||||/ ||"}, strings.NewReader("ignored"), &output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "7"+"\n"+"7" {
		t.Fatalf("two arguments: %q", got)
	}
}
func TestTallyBarsRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runTallyBars([]string{"--missing-argument-mode"}, strings.NewReader("||||/ ||"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedTallyBarsWriter struct{}

func (rejectedTallyBarsWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestTallyBarsPropagatesOutputFailure(t *testing.T) {
	if err := runTallyBars(nil, strings.NewReader("||||/ ||"), rejectedTallyBarsWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
