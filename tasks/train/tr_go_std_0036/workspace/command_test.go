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
func TestSpoolHexAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runSpoolHex(nil, strings.NewReader("5sdp"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "414243" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestSpoolHexBatchOption(t *testing.T) {
	d, _ := json.Marshal(map[string]string{"input": "5sdp"})
	raw := string(d) + "\n" + string(d) + "\n"
	var output bytes.Buffer
	if err := runSpoolHex([]string{"--records"}, strings.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&output)
	for i := 0; i < 2; i++ {
		var row map[string]string
		if err := dec.Decode(&row); err != nil || row["output"] != "414243" {
			t.Fatalf("record %d: %v (%v)", i, row, err)
		}
	}
}
func TestSpoolHexRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runSpoolHex([]string{"--missing-argument-mode"}, strings.NewReader("5sdp"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedSpoolHexWriter struct{}

func (rejectedSpoolHexWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestSpoolHexPropagatesOutputFailure(t *testing.T) {
	if err := runSpoolHex(nil, strings.NewReader("5sdp"), rejectedSpoolHexWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
