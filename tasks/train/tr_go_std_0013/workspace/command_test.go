package main

import (
	"bytes"
	"encoding/json"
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
func TestLensTicksAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runLensTicks(nil, strings.NewReader("+1.25"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "5" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestLensTicksBatchOption(t *testing.T) {
	raw, _ := json.Marshal([]string{"+1.25", "+1.25"})
	var output bytes.Buffer
	if err := runLensTicks([]string{"-list"}, bytes.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(output.Bytes(), &got); err != nil || len(got) != 2 || got[0] != "5" || got[1] != "5" {
		t.Fatalf("list: %q, %v", output.Bytes(), err)
	}
}
func TestLensTicksRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runLensTicks([]string{"--missing-argument-mode"}, strings.NewReader("+1.25"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedLensTicksWriter struct{}

func (rejectedLensTicksWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestLensTicksPropagatesOutputFailure(t *testing.T) {
	if err := runLensTicks(nil, strings.NewReader("+1.25"), rejectedLensTicksWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
