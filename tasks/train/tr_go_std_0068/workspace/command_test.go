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
func TestCaptionUTF16AsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runCaptionUTF16(nil, strings.NewReader("//5OAG8A"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "No" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestCaptionUTF16BatchOption(t *testing.T) {
	d, _ := json.Marshal(map[string]string{"input": "//5OAG8A"})
	raw := string(d) + "\n" + string(d) + "\n"
	var output bytes.Buffer
	if err := runCaptionUTF16([]string{"--records"}, strings.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&output)
	for i := 0; i < 2; i++ {
		var row map[string]string
		if err := dec.Decode(&row); err != nil || row["output"] != "No" {
			t.Fatalf("record %d: %v (%v)", i, row, err)
		}
	}
}
func TestCaptionUTF16RejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runCaptionUTF16([]string{"--missing-argument-mode"}, strings.NewReader("//5OAG8A"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedCaptionUTF16Writer struct{}

func (rejectedCaptionUTF16Writer) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestCaptionUTF16PropagatesOutputFailure(t *testing.T) {
	if err := runCaptionUTF16(nil, strings.NewReader("//5OAG8A"), rejectedCaptionUTF16Writer{}); err == nil {
		t.Fatal("lost output error")
	}
}
