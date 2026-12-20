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
func TestProofBlockAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runProofBlock(nil, strings.NewReader("one\r\n..lead\r\n.\r\nnext"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "one\n.lead\n" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestProofBlockBatchOption(t *testing.T) {
	raw, _ := json.Marshal([]string{"one\r\n..lead\r\n.\r\nnext", "one\r\n..lead\r\n.\r\nnext"})
	var output bytes.Buffer
	if err := runProofBlock([]string{"-list"}, bytes.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(output.Bytes(), &got); err != nil || len(got) != 2 || got[0] != "one\n.lead\n" || got[1] != "one\n.lead\n" {
		t.Fatalf("list: %q, %v", output.Bytes(), err)
	}
}
func TestProofBlockRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runProofBlock([]string{"--missing-argument-mode"}, strings.NewReader("one\r\n..lead\r\n.\r\nnext"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedProofBlockWriter struct{}

func (rejectedProofBlockWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestProofBlockPropagatesOutputFailure(t *testing.T) {
	if err := runProofBlock(nil, strings.NewReader("one\r\n..lead\r\n.\r\nnext"), rejectedProofBlockWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
