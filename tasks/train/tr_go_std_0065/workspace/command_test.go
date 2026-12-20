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
func TestSwatchOverAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runSwatchOver(nil, strings.NewReader("{\"fg\":[255,0,0,0],\"bg\":[0,0,255]}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "#0000ff" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestSwatchOverBatchOption(t *testing.T) {
	raw, _ := json.Marshal([]string{"{\"fg\":[255,0,0,0],\"bg\":[0,0,255]}", "{\"fg\":[255,0,0,0],\"bg\":[0,0,255]}"})
	var output bytes.Buffer
	if err := runSwatchOver([]string{"-list"}, bytes.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(output.Bytes(), &got); err != nil || len(got) != 2 || got[0] != "#0000ff" || got[1] != "#0000ff" {
		t.Fatalf("list: %q, %v", output.Bytes(), err)
	}
}
func TestSwatchOverRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runSwatchOver([]string{"--missing-argument-mode"}, strings.NewReader("{\"fg\":[255,0,0,0],\"bg\":[0,0,255]}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedSwatchOverWriter struct{}

func (rejectedSwatchOverWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestSwatchOverPropagatesOutputFailure(t *testing.T) {
	if err := runSwatchOver(nil, strings.NewReader("{\"fg\":[255,0,0,0],\"bg\":[0,0,255]}"), rejectedSwatchOverWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
