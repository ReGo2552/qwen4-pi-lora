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
func TestKeyDurationAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runKeyDuration(nil, strings.NewReader(".-/.."), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "15" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestKeyDurationBatchOption(t *testing.T) {
	raw, _ := json.Marshal([]string{".-/..", ".-/.."})
	var output bytes.Buffer
	if err := runKeyDuration([]string{"-list"}, bytes.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(output.Bytes(), &got); err != nil || len(got) != 2 || got[0] != "15" || got[1] != "15" {
		t.Fatalf("list: %q, %v", output.Bytes(), err)
	}
}
func TestKeyDurationRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runKeyDuration([]string{"--missing-argument-mode"}, strings.NewReader(".-/.."), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedKeyDurationWriter struct{}

func (rejectedKeyDurationWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestKeyDurationPropagatesOutputFailure(t *testing.T) {
	if err := runKeyDuration(nil, strings.NewReader(".-/.."), rejectedKeyDurationWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
