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
func TestHexTapeAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runHexTape(nil, strings.NewReader("0a FF # ff\n 1b"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "0AFF1B" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestHexTapeBatchOption(t *testing.T) {
	raw, _ := json.Marshal([]string{"0a FF # ff\n 1b", "0a FF # ff\n 1b"})
	var output bytes.Buffer
	if err := runHexTape([]string{"-list"}, bytes.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(output.Bytes(), &got); err != nil || len(got) != 2 || got[0] != "0AFF1B" || got[1] != "0AFF1B" {
		t.Fatalf("list: %q, %v", output.Bytes(), err)
	}
}
func TestHexTapeRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runHexTape([]string{"--missing-argument-mode"}, strings.NewReader("0a FF # ff\n 1b"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedHexTapeWriter struct{}

func (rejectedHexTapeWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestHexTapePropagatesOutputFailure(t *testing.T) {
	if err := runHexTape(nil, strings.NewReader("0a FF # ff\n 1b"), rejectedHexTapeWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
