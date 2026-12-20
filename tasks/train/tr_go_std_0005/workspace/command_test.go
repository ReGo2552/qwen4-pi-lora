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
func TestNoteNumberAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runNoteNumber(nil, strings.NewReader("A4"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "69" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestNoteNumberBatchOption(t *testing.T) {
	raw, _ := json.Marshal([]string{"A4", "A4"})
	var output bytes.Buffer
	if err := runNoteNumber([]string{"-list"}, bytes.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(output.Bytes(), &got); err != nil || len(got) != 2 || got[0] != "69" || got[1] != "69" {
		t.Fatalf("list: %q, %v", output.Bytes(), err)
	}
}
func TestNoteNumberRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runNoteNumber([]string{"--missing-argument-mode"}, strings.NewReader("A4"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedNoteNumberWriter struct{}

func (rejectedNoteNumberWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestNoteNumberPropagatesOutputFailure(t *testing.T) {
	if err := runNoteNumber(nil, strings.NewReader("A4"), rejectedNoteNumberWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
