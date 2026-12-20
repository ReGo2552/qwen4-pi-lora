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
func TestEndpointCardsAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runEndpointCards(nil, strings.NewReader("[::1]:0080"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "::1 | 80" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestEndpointCardsBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runEndpointCards([]string{"-check", "-value", "[::1]:0080"}, strings.NewReader("ignored"), &output); err != nil || output.Len() != 0 {
		t.Fatalf("check: %q, %v", output.Bytes(), err)
	}
	if err := runEndpointCards([]string{"-value", "[::1]:0080"}, strings.NewReader("ignored"), &output); err != nil || output.String() != "::1 | 80" {
		t.Fatalf("literal: %q, %v", output.String(), err)
	}
}
func TestEndpointCardsRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runEndpointCards([]string{"--missing-argument-mode"}, strings.NewReader("[::1]:0080"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedEndpointCardsWriter struct{}

func (rejectedEndpointCardsWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestEndpointCardsPropagatesOutputFailure(t *testing.T) {
	if err := runEndpointCards(nil, strings.NewReader("[::1]:0080"), rejectedEndpointCardsWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
