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
func TestTokenRadixAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runTokenRadix(nil, strings.NewReader("-1"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "11" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestTokenRadixBatchOption(t *testing.T) {
	raw, _ := json.Marshal([]string{"-1", "-1"})
	var output bytes.Buffer
	if err := runTokenRadix([]string{"-list"}, bytes.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(output.Bytes(), &got); err != nil || len(got) != 2 || got[0] != "11" || got[1] != "11" {
		t.Fatalf("list: %q, %v", output.Bytes(), err)
	}
}
func TestTokenRadixRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runTokenRadix([]string{"--missing-argument-mode"}, strings.NewReader("-1"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedTokenRadixWriter struct{}

func (rejectedTokenRadixWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestTokenRadixPropagatesOutputFailure(t *testing.T) {
	if err := runTokenRadix(nil, strings.NewReader("-1"), rejectedTokenRadixWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
