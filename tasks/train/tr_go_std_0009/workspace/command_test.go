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
func TestPaintRampAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runPaintRamp(nil, strings.NewReader("0 5 3"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "0,3,5" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestPaintRampBatchOption(t *testing.T) {
	raw, _ := json.Marshal([]string{"0 5 3", "0 5 3"})
	var output bytes.Buffer
	if err := runPaintRamp([]string{"-list"}, bytes.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(output.Bytes(), &got); err != nil || len(got) != 2 || got[0] != "0,3,5" || got[1] != "0,3,5" {
		t.Fatalf("list: %q, %v", output.Bytes(), err)
	}
}
func TestPaintRampRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runPaintRamp([]string{"--missing-argument-mode"}, strings.NewReader("0 5 3"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedPaintRampWriter struct{}

func (rejectedPaintRampWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestPaintRampPropagatesOutputFailure(t *testing.T) {
	if err := runPaintRamp(nil, strings.NewReader("0 5 3"), rejectedPaintRampWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
