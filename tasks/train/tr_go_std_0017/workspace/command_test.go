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
func TestCountStitchesAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runCountStitches(nil, strings.NewReader("2KPK"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "3:1" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestCountStitchesBatchOption(t *testing.T) {
	raw, _ := json.Marshal([]string{"2KPK", "2KPK"})
	var output bytes.Buffer
	if err := runCountStitches([]string{"-list"}, bytes.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(output.Bytes(), &got); err != nil || len(got) != 2 || got[0] != "3:1" || got[1] != "3:1" {
		t.Fatalf("list: %q, %v", output.Bytes(), err)
	}
}
func TestCountStitchesRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runCountStitches([]string{"--missing-argument-mode"}, strings.NewReader("2KPK"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedCountStitchesWriter struct{}

func (rejectedCountStitchesWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestCountStitchesPropagatesOutputFailure(t *testing.T) {
	if err := runCountStitches(nil, strings.NewReader("2KPK"), rejectedCountStitchesWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
