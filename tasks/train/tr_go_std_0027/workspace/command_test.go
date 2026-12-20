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
func TestStencilHintsAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runStencilHints(nil, strings.NewReader("{\"Path\":\"/sheet?marks=1\",\"Inspect\":[\"Link\"]}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "200|</base.css>; rel=preload; as=style;</marks.svg>; rel=preload; as=image|sheet" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestStencilHintsBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runStencilHints([]string{"--args", "{\"Path\":\"/sheet?marks=1\",\"Inspect\":[\"Link\"]}", "{\"Path\":\"/sheet?marks=1\",\"Inspect\":[\"Link\"]}"}, strings.NewReader("ignored"), &output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "200|</base.css>; rel=preload; as=style;</marks.svg>; rel=preload; as=image|sheet"+"\n"+"200|</base.css>; rel=preload; as=style;</marks.svg>; rel=preload; as=image|sheet" {
		t.Fatalf("two arguments: %q", got)
	}
}
func TestStencilHintsRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runStencilHints([]string{"--missing-argument-mode"}, strings.NewReader("{\"Path\":\"/sheet?marks=1\",\"Inspect\":[\"Link\"]}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedStencilHintsWriter struct{}

func (rejectedStencilHintsWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestStencilHintsPropagatesOutputFailure(t *testing.T) {
	if err := runStencilHints(nil, strings.NewReader("{\"Path\":\"/sheet?marks=1\",\"Inspect\":[\"Link\"]}"), rejectedStencilHintsWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
