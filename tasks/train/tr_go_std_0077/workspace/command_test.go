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
func TestProofPartsAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runProofParts(nil, strings.NewReader("[{\"Name\":\"clip\",\"Filename\":\"note.txt\",\"Text\":\"hi\"},{\"Name\":\"clip\",\"Text\":\"end\"}]"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "[[\"clip\",\"note.txt\",\"hi\"],[\"clip\",\"\",\"end\"]]" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestProofPartsBatchOption(t *testing.T) {
	raw, _ := json.Marshal([]string{"[{\"Name\":\"clip\",\"Filename\":\"note.txt\",\"Text\":\"hi\"},{\"Name\":\"clip\",\"Text\":\"end\"}]", "[{\"Name\":\"clip\",\"Filename\":\"note.txt\",\"Text\":\"hi\"},{\"Name\":\"clip\",\"Text\":\"end\"}]"})
	var output bytes.Buffer
	if err := runProofParts([]string{"-list"}, bytes.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(output.Bytes(), &got); err != nil || len(got) != 2 || got[0] != "[[\"clip\",\"note.txt\",\"hi\"],[\"clip\",\"\",\"end\"]]" || got[1] != "[[\"clip\",\"note.txt\",\"hi\"],[\"clip\",\"\",\"end\"]]" {
		t.Fatalf("list: %q, %v", output.Bytes(), err)
	}
}
func TestProofPartsRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runProofParts([]string{"--missing-argument-mode"}, strings.NewReader("[{\"Name\":\"clip\",\"Filename\":\"note.txt\",\"Text\":\"hi\"},{\"Name\":\"clip\",\"Text\":\"end\"}]"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedProofPartsWriter struct{}

func (rejectedProofPartsWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestProofPartsPropagatesOutputFailure(t *testing.T) {
	if err := runProofParts(nil, strings.NewReader("[{\"Name\":\"clip\",\"Filename\":\"note.txt\",\"Text\":\"hi\"},{\"Name\":\"clip\",\"Text\":\"end\"}]"), rejectedProofPartsWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
