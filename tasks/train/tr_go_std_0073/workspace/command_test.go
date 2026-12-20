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
func TestSnapOffsetsAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runSnapOffsets(nil, strings.NewReader("1s\n500ms\n-500ms"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "1s\n-1s" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestSnapOffsetsBatchOption(t *testing.T) {
	raw, _ := json.Marshal([]string{"1s\n500ms\n-500ms", "1s\n500ms\n-500ms"})
	var output bytes.Buffer
	if err := runSnapOffsets([]string{"-list"}, bytes.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(output.Bytes(), &got); err != nil || len(got) != 2 || got[0] != "1s\n-1s" || got[1] != "1s\n-1s" {
		t.Fatalf("list: %q, %v", output.Bytes(), err)
	}
}
func TestSnapOffsetsRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runSnapOffsets([]string{"--missing-argument-mode"}, strings.NewReader("1s\n500ms\n-500ms"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedSnapOffsetsWriter struct{}

func (rejectedSnapOffsetsWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestSnapOffsetsPropagatesOutputFailure(t *testing.T) {
	if err := runSnapOffsets(nil, strings.NewReader("1s\n500ms\n-500ms"), rejectedSnapOffsetsWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
