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
func TestLiteralBytesAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runLiteralBytes(nil, strings.NewReader("\"я\"\n\"a\\nb\""), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "2,3" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestLiteralBytesBatchOption(t *testing.T) {
	d, _ := json.Marshal(map[string]string{"input": "\"я\"\n\"a\\nb\""})
	raw := string(d) + "\n" + string(d) + "\n"
	var output bytes.Buffer
	if err := runLiteralBytes([]string{"--records"}, strings.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&output)
	for i := 0; i < 2; i++ {
		var row map[string]string
		if err := dec.Decode(&row); err != nil || row["output"] != "2,3" {
			t.Fatalf("record %d: %v (%v)", i, row, err)
		}
	}
}
func TestLiteralBytesRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runLiteralBytes([]string{"--missing-argument-mode"}, strings.NewReader("\"я\"\n\"a\\nb\""), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedLiteralBytesWriter struct{}

func (rejectedLiteralBytesWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestLiteralBytesPropagatesOutputFailure(t *testing.T) {
	if err := runLiteralBytes(nil, strings.NewReader("\"я\"\n\"a\\nb\""), rejectedLiteralBytesWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
