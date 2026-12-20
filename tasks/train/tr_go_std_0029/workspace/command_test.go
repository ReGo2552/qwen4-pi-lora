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
func TestProofRedirectAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runProofRedirect(nil, strings.NewReader("{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\" A+B & C \",\"Inspect\":[\"Location\"]}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "303|/proof?title=A%2BB+%26+C|" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestProofRedirectBatchOption(t *testing.T) {
	raw, _ := json.Marshal([]string{"{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\" A+B & C \",\"Inspect\":[\"Location\"]}", "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\" A+B & C \",\"Inspect\":[\"Location\"]}"})
	var output bytes.Buffer
	if err := runProofRedirect([]string{"-list"}, bytes.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(output.Bytes(), &got); err != nil || len(got) != 2 || got[0] != "303|/proof?title=A%2BB+%26+C|" || got[1] != "303|/proof?title=A%2BB+%26+C|" {
		t.Fatalf("list: %q, %v", output.Bytes(), err)
	}
}
func TestProofRedirectRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runProofRedirect([]string{"--missing-argument-mode"}, strings.NewReader("{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\" A+B & C \",\"Inspect\":[\"Location\"]}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedProofRedirectWriter struct{}

func (rejectedProofRedirectWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestProofRedirectPropagatesOutputFailure(t *testing.T) {
	if err := runProofRedirect(nil, strings.NewReader("{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\" A+B & C \",\"Inspect\":[\"Location\"]}"), rejectedProofRedirectWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
